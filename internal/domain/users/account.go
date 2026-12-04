package users

import (
	"context"
	"errors"

	"c4015/internal/jobs"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidVerification = errors.New("verification link is invalid or expired")

// UpdateUsername changes the public display name stored in users.
func (repo *Repository) UpdateUsername(ctx context.Context, userID, username string) error {
	// DONE: Update the active user's username and updated_at in users using parameterized prepared statements.

	_, err := repo.db.Exec(ctx, `
		UPDATE users 
		SET username = $1, updated_at = NOW()
		WHERE id = $2
	`, username, userID)

	return err
}

// Deactivate marks the account in users as deleted so it can no longer be used to sign in.
func (repo *Repository) Deactivate(ctx context.Context, userID string) error {
	// DONE: Soft-delete the account by setting deleted_at in users using parameterized prepared statements; preserve its posts.

	_, err := repo.db.Exec(ctx, `
		UPDATE users
		SET deleted_at = NOW()
		WHERE id = $1
	`, userID)

	return err
}

// SaveVerification stores a token in email_verifications and an email job in jobs together,
// ensuring the queued email has a matching verification token.
func (repo *Repository) SaveVerification(ctx context.Context, request TokenRequest) error {
	// DONE: Replace the user's token hash and expiration in email_verifications and queue the email in jobs
	// in one transaction using parameterized prepared statements.
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var userID string

	err = tx.QueryRow(ctx, `
		SELECT id::text FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE
	`, request.UserID).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidVerification
	}

	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO email_verifications (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id)
		DO UPDATE SET
			token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at
	`, request.UserID, request.TokenHash, request.ExpiresAt)

	if err != nil {
		return err
	}

	if err := jobs.EnqueueEmail(ctx, tx, request.Email); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// VerifyEmail uses email_verifications to confirm email ownership in users and prevent token reuse.
func (repo *Repository) VerifyEmail(ctx context.Context, tokenHash string) error {
	// DONE: Delete an unexpired token from email_verifications and set email_verified_at in users
	// in one transaction using parameterized prepared statements.
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var userID string

	// Lock the user account first.
	err = tx.QueryRow(ctx, `
		SELECT u.id::text FROM users u JOIN email_verifications e ON e.user_id = u.id
		WHERE e.token_hash = $1 AND u.deleted_at IS NULL FOR UPDATE OF u
		`, tokenHash).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidVerification
	}

	if err != nil {
		return err
	}

	var consumedID string

	err = tx.QueryRow(ctx, `
		DELETE FROM email_verifications
		WHERE user_id = $1
			AND token_hash = $2
			AND expires_at > NOW()
		RETURNING user_id::text
	`, userID, tokenHash).Scan(&consumedID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidVerification
	}

	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET email_verified_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, userID)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
