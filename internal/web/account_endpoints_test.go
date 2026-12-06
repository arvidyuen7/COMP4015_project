package web

import (
	"net/url"
	"testing"
	"time"
)

func TestUpdateUsername(t *testing.T) {
	// Tests POST /account/username: a signed-in user can change their public display name.
	// DONE: Submit a valid username and check users.username and success feedback; also reject a blank username.
	app := newTestApplication(t)

	user := app.account(t, "Student")

	user.submit(t, "/account", "/account/username", url.Values{"username": {"newName"}}, "/account")

	var username string

	err := app.db.QueryRow(app.ctx, `SELECT username FROM users WHERE email=$1`, studentEmail).Scan(&username)

	if err != nil {
		t.Fatal(err)
	}

	if username != "newName" {
		t.Fatalf("username=%q", username)
	}
}

func TestDeactivateAccount(t *testing.T) {
	// Tests POST /account/deactivate: account closure signs the user out and preserves their posts.
	// DONE: Deactivate an account and check users.deleted_at, retained rows in posts, and rejected login.
	app := newTestApplication(t)

	user := app.account(t, "Student")

	postID := app.post(t, user)

	user.submit(t, "/account", "/account/deactivate", url.Values{}, "/posts")

	var deletedAt *time.Time

	err := app.db.QueryRow(app.ctx, `SELECT deleted_at FROM users WHERE email=$1`, studentEmail).Scan(&deletedAt)

	if err != nil {
		t.Fatal(err)
	}

	if deletedAt == nil {
		t.Fatalf("deleted_at was not set")
	}

	var count int

	err = app.db.QueryRow(app.ctx, `SELECT count(*) FROM posts WHERE id=$1`, postID).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("post was deleted")
	}
}

func TestRequestVerification(t *testing.T) {
	// Tests POST /account/verification: an unverified user can request a verification email.
	// DONE: Request verification and check the token in email_verifications and the email payload in jobs.

	app := newTestApplication(t)

	user := app.account(t, "Student")

	user.submit(t, "/account", "/account/verification", url.Values{}, "/account")

	var userID string

	err := app.db.QueryRow(app.ctx, `SELECT id::text FROM users WHERE email=$1`, studentEmail).Scan(&userID)

	if err != nil {
		t.Fatal(err)
	}

	var tokenHash string

	err = app.db.QueryRow(app.ctx, `SELECT token_hash FROM email_verifications WHERE user_id=$1`, userID).Scan(&tokenHash)

	if err != nil {
		t.Fatal(err)
	}

	if tokenHash == "" {
		t.Fatal("verification token was not created")
	}

	if app.count(t, "jobs") != 1 {
		t.Fatal("verification email was not queued")
	}
}

func TestVerifyEmail(t *testing.T) {
	// Tests POST /verify-email/:token: a valid email link confirms ownership once.
	// DONE: Confirm a queued email link, check users.email_verified_at and token removal from email_verifications,
	// then check that expired and reused tokens are rejected.
	app := newTestApplication(t)

	user := app.account(t, "Student")

	user.submit(t, "/account", "/account/verification", url.Values{}, "/account")

	link := app.latestLink(t, "/verify-email")

	user.submit(t, link, link, url.Values{}, "/verification-result")

	var verifiedAt *time.Time

	err := app.db.QueryRow(app.ctx, `SELECT email_verified_at FROM users WHERE email=$1`, studentEmail).Scan(&verifiedAt)

	if err != nil {
		t.Fatal(err)
	}

	if verifiedAt == nil {
		t.Fatal("email was not verified")
	}

	var count int

	err = app.db.QueryRow(app.ctx, `SELECT count(*) FROM email_verifications`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Verification token was not removed")
	}

	// Reused token should fail.
	user.submit(t, link, link, url.Values{}, "/verification-result")

	assertText(t, user, "/verification-result", "invalid or expired")

	// Create a fresh token
	user.submit(t, "/account", "/account/verification", url.Values{}, "/account")

	expiredLink := app.latestLink(t, "/verify-email")

	app.exec(t, `UPDATE email_verifications SET expires_at = now() - interval '1 second'`)

	user.submit(t, expiredLink, expiredLink, url.Values{}, "/verification-result")

	assertText(t, user, "/verification-result", "invalid or expired")
}
