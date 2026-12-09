package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type userIDKey struct{}

var errNotLoggedIn = errors.New("not logged in")

func (s *server) currentUserID(req *http.Request) (int, error) {
	cookie, err := req.Cookie("session_id")
	if err != nil {
		return 0, errNotLoggedIn
	}
	var userID int
	err = s.pool.QueryRow(req.Context(),
		"select user_id from sessions where session_id = $1 and expires_at > now()",
		cookie.Value,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errNotLoggedIn
	}
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (s *server) requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		userID, err := s.currentUserID(req)
		if errors.Is(err, errNotLoggedIn) {
			http.Redirect(w, req, "/signin", http.StatusSeeOther)
			return
		}
		if err != nil {
			slog.Error("session check failed", "err", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(req.Context(), userIDKey{}, userID)
		req = req.WithContext(ctx)

		next.ServeHTTP(w, req)
	})
}

func userIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey{}).(int)
	return id, ok
}

func (s *server) createSession(w http.ResponseWriter, req *http.Request, userID int) error {
	sessionID := rand.Text()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	_, err := s.pool.Exec(req.Context(),
		"insert into sessions (session_id, user_id, expires_at) values ($1, $2, $3)",
		sessionID, userID, expiresAt)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.secureCookie,
	})

	return nil
}

func (s *server) deleteSession(w http.ResponseWriter, req *http.Request) error {
	cookie, err := req.Cookie("session_id")
	if err != nil {
		return errNotLoggedIn
	}
	_, err = s.pool.Exec(req.Context(), "delete from sessions where session_id = $1", cookie.Value)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.secureCookie,
	})
	return nil
}

func limitBody(next http.Handler) http.Handler {
	const maxBodyBytes = 64 << 10
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req.Body = http.MaxBytesReader(w, req.Body, maxBodyBytes)

		next.ServeHTTP(w, req)
	})
}
