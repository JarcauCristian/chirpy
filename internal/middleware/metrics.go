package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/JarcauCristian/chirpy/internal/config"
)

const ConfigKey = "ChirpyConfig"

func MiddlewareMetricsInc(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.Pattern, "/app") {
				cfg.FileServerHits.Add(1)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func MiddlewareApiConfig(cfg *config.Config) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(context.WithValue(r.Context(), ConfigKey, cfg))
			next(w, r)
		}
	}
}
