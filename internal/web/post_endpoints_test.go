package web

import (
	"net/url"
	"testing"
)

func TestUpdatePost(t *testing.T) {
	// Tests POST /posts/:id/edit: only the owner can change a post.
	// DONE: Submit an edit and check the row in posts and success feedback; reject another user's edit.
	app := newTestApplication(t)

	owner := app.account(t, "Student")
	postID := app.post(t, owner)

	owner.submit(t, "/posts/"+postID+"/edit", "/posts/"+postID+"/edit", url.Values{"title": {"Updated Title"}, "body": {"Updated Body"}}, "/posts")

	var title string
	var body string

	err := app.db.QueryRow(app.ctx, `SELECT title, body FROM posts WHERE id=$1`, postID).Scan(&title, &body)

	if err != nil {
		t.Fatal(err)
	}

	if title != "Updated Title" {
		t.Fatal("title was not updated")
	}

	other := app.account(t, "Student2")

	response := other.submitForm(
		t,
		"/posts/"+postID+"/edit",
		"/posts/"+postID+"/edit",
		url.Values{
			"title": {"Hacked"},
			"body":  {"Hacked"},
		},
	)

	if response.Code != 404 {
		t.Fatal(response.Code, response.Header(), response.Body.String())
	}

	err = app.db.QueryRow(app.ctx, `SELECT title, body FROM posts WHERE id=$1`, postID).Scan(&title, &body)

	if title == "Hacked" || body == "Hacked" {
		t.Fatal("Other user updated post")
	}
}

func TestDeletePost(t *testing.T) {
	// Tests POST /posts/:id/delete: only the owner can delete a post.
	// DONE: Delete a post and check its removal from posts and success feedback; reject another user's deletion.
	app := newTestApplication(t)
	owner := app.account(t, "Student")
	postID := app.post(t, owner)

	owner.submit(
		t,
		"/posts",
		"/posts/"+postID+"/delete",
		url.Values{},
		"/posts",
	)

	var count int

	err := app.db.QueryRow(
		app.ctx,
		`SELECT count(*)
		 FROM posts
		 WHERE id=$1`,
		postID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Post was not deleted by owner")
	}

	// Create another post and delete by another user
	postID = app.post(t, owner)
	other := app.account(t, "Student2")

	response := other.submitForm(
		t,
		"/posts",
		"/posts/"+postID+"/delete",
		url.Values{},
	)

	if response.Code != 404 {
		t.Fatal(response.Code, response.Header(), response.Body.String())
	}

	err = app.db.QueryRow(
		app.ctx,
		`SELECT count(*)
		 FROM posts
		 WHERE id=$1`,
		postID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count == 0 {
		t.Fatal("Other user was able to delete post.")
	}
}
