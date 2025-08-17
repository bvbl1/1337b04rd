package middleware

import (
	"1337b04rd/domain/entities"
	"1337b04rd/domain/services"
	"context"
	"log/slog"
	"net/http"
)

const SessionCookieName = "1337_session"

func SessionMiddleware(sessionService *services.SessionService) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			slog.Info("Processing request", "path", r.URL.Path, "method", r.Method)

			cookie, err := r.Cookie(SessionCookieName)
			var session *entities.Session
			if err != nil {
				slog.Info("No session cookie found", "error", err)
			} else {
				slog.Info("Found session cookie", "session_id", cookie.Value)
				session, err = sessionService.GetSessionByID(r.Context(), cookie.Value)
				if err != nil {
					slog.Error("Failed to retrieve session", "session_id", cookie.Value, "error", err)
				} else if session == nil {
					slog.Info("Session not found or expired", "session_id", cookie.Value)
				}
			}

			if session == nil {
				slog.Info("Creating new session")
				session, err = sessionService.CreateSession(r.Context())
				if err != nil {
					slog.Error("Failed to create session", "error", err)
					http.Error(w, "Internal server error", http.StatusInternalServerError)
					return
				}
				slog.Info("Created new session", "session_id", session.SessionID, "id", session.ID)
				http.SetCookie(w, &http.Cookie{
					Name:     SessionCookieName,
					Value:    session.SessionID,
					Expires:  session.ExpiresAt,
					HttpOnly: true,
					Secure:   false, // True in production
					SameSite: http.SameSiteStrictMode,
					Path:     "/",
				})
			}

			ctx := context.WithValue(r.Context(), "session", session)
			slog.Info("Session attached to context", "session_id", session.SessionID, "id", session.ID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
