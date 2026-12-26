package middleware

import (
	"context"
	"net/http"

	"github.com/JarcauCristian/chirpy/internal/auth"
	"github.com/JarcauCristian/chirpy/internal/config"
)

const UserIDKey = "UserID"

func AuthorizationMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := r.Context().Value(ConfigKey).(*config.Config)

		token, err := auth.GetBearerToken(r.Header)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		userID, err := auth.ValidateJWT(token, cfg.TokenSecret)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
		}

		r = r.WithContext(context.WithValue(r.Context(), UserIDKey, userID))

		next.ServeHTTP(w, r)
	}
}
