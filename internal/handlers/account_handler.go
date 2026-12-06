package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"c4015/internal/auth"
	"c4015/internal/domain/users"
	"c4015/internal/httpkit"
	"c4015/internal/session"
	authui "c4015/internal/ui/auth"
)

// UpdateUsername handles the account form submission for changing the user's public display name.
func (h *AuthHandler) UpdateUsername(c *gin.Context) {
	// DONE: Parse the username, call the service, then flash validation errors or success and redirect.
	r := c.Request

	if err := r.ParseForm(); err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{
			Message: "Unable to read the form. Please try again.",
		})

		c.Redirect(http.StatusSeeOther, "/account")
		return
	}

	username := strings.TrimSpace(
		r.PostForm.Get("username"),
	)

	err := h.service.UpdateUsername(r.Context(), auth.CurrentUser(r.Context()), username)

	var invalid *auth.ValidationError

	if errors.As(err, &invalid) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{
			FieldErrors: invalid.FieldErrors,
		})

		c.Redirect(http.StatusSeeOther, "/account")
		return
	}

	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your username has been updated.",
	})

	c.Redirect(http.StatusSeeOther, "/account")
}

// Deactivate handles an account closure request and signs the user out.
func (h *AuthHandler) Deactivate(c *gin.Context) {
	// DONE: Deactivate the current user through the service, destroy the session (which will log the user out), and redirect.
	r := c.Request

	if err := r.ParseForm(); err != nil {
		session.AddFlash(r.Context(), h.sessions, session.Flash{
			Message: "Unable to read the form. Please try again.",
		})

		c.Redirect(http.StatusSeeOther, "/account")
		return
	}

	err := h.service.Deactivate(r.Context(), auth.CurrentUser(r.Context()))

	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your account has been deactivated.",
	})

	//Destroy the session
	if err := h.sessions.Destroy(r.Context()); err != nil {
		httpkit.ServerError(c, err)
		return
	}

	c.Redirect(http.StatusSeeOther, "/posts")
}

// RequestVerification handles the user's request for an email verification link.
func (h *AuthHandler) RequestVerification(c *gin.Context) {
	// DONE: Request a verification email for the current user, flash the result, and redirect.
	r := c.Request

	user := auth.CurrentUser(r.Context())

	err := h.service.RequestVerification(r.Context(), user)
	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "A verification email will be sent shortly."})
	c.Redirect(http.StatusSeeOther, "/account")
}

func (h *AuthHandler) ShowVerification(c *gin.Context) {
	// Following an email link only displays a confirmation form. POST consumes it.
	token := c.Param("token")
	c.Header("Referrer-Policy", "no-referrer")
	httpkit.Render(c, authui.VerifyEmail(token))
}

// VerifyEmail handles confirmation of an email link and directs the user to the result page.
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	// DONE: Pass the URL token to the service, then flash the result and redirect to the result page.
	r := c.Request
	token := c.Param("token")

	err := h.service.VerifyEmail(r.Context(), token)

	if errors.Is(err, users.ErrInvalidVerification) {
		session.AddFlash(r.Context(), h.sessions, session.Flash{
			Message: "That verification link is invalid or expired.",
		})
		c.Redirect(http.StatusSeeOther, "/verification-result")
		return
	}

	if err != nil {
		httpkit.ServerError(c, err)
		return
	}

	session.AddFlash(r.Context(), h.sessions, session.Flash{
		Kind:    session.Success,
		Message: "Your email address has been verified.",
	})
	c.Redirect(http.StatusSeeOther, "/verification-result")
}

func (h *AuthHandler) ShowVerificationResult(c *gin.Context) {
	r := c.Request
	flash := session.PopFlash(r.Context(), h.sessions)
	httpkit.Render(c, authui.VerificationResult(flash))
}
