package handle

import (
	"fmt"
	"net/http"
	"os"

	"github.com/JarcauCristian/chirpy/internal/config"
	"github.com/JarcauCristian/chirpy/internal/middleware"
)

func extractConfigFromContext(w http.ResponseWriter, r *http.Request) (*config.Config, bool) {
	cfg, ok := r.Context().Value(middleware.ConfigKey).(*config.Config)
	if !ok {
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Metrics are unavailable!"))
		return nil, false
	}
	return cfg, true
}

func MetricsHandle(w http.ResponseWriter, r *http.Request) {
	cfg, ok := extractConfigFromContext(w, r)
	if !ok {
		return
	}

	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.FileServerHits.Load())))
}

func ResetHandle(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	cfg, ok := extractConfigFromContext(w, r)
	if !ok {
		return
	}

	if os.Getenv("PLATFORM") != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	cfg.FileServerHits.Store(0)

	if err := cfg.DbQueries.DeleteUsers(r.Context()); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := cfg.DbQueries.DeleteChirps(r.Context()); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
