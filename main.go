package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/JarcauCristian/chirpy/internal/config"
	"github.com/JarcauCristian/chirpy/internal/handle"
	"github.com/JarcauCristian/chirpy/internal/middleware"
)

func parseArgs(args []string) (*config.Config, error) {
	idx := 1
	c := config.NewConfig()

	for idx < len(args)-1 {
		if args[idx] == "--port" {
			if err := c.SetPort(args[idx+1], false); err != nil {
				return nil, err
			}
			idx += 1
		}
		idx += 1
	}

	return &c, nil
}

func setupConfig() *config.Config {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load the environment file: err=%s", err.Error())
	}

	cfg, err := parseArgs(os.Args)
	if err != nil {
		log.Fatalf("Failed to build the configuration from the arguments: err=%s", err.Error())
	}

	if err := cfg.SetDbQueries("", true); err != nil {
		log.Fatalf("Failed to setup the database: err=%s", err.Error())
	}

	if err := cfg.SetTokenSecret("", true); err != nil {
		log.Fatalf("Failed to setup the token secret: err=%s", err.Error())
	}

	if err := cfg.SetPolkaKey("", true); err != nil {
		log.Fatalf("Failed to setup the Polka key: err=%s", err.Error())
	}

	return cfg
}

func setupRoutes(cfg *config.Config, mux *http.ServeMux) {
	metricsMiddleware := middleware.MiddlewareMetricsInc(cfg)
	apiConfigMiddleware := middleware.MiddlewareApiConfig(cfg)

	mux.HandleFunc("GET /api/healthz", handle.HealthzHandle)
	mux.Handle("POST /api/login", apiConfigMiddleware(handle.LoginHandle))
	mux.Handle("POST /api/refresh", apiConfigMiddleware(handle.RefreshTokenHandle))
	mux.Handle("POST /api/revoke", apiConfigMiddleware(handle.RevokeRefreshTokenHandle))

	mux.Handle("POST /api/users", apiConfigMiddleware(handle.CreateUserHandle))
	mux.Handle(
		"PUT /api/users",
		apiConfigMiddleware(
			middleware.AuthorizationMiddleware(
				handle.UpdateUserHandle,
			),
		),
	)

	mux.Handle(
		"POST /api/chirps",
		apiConfigMiddleware(
			middleware.AuthorizationMiddleware(
				handle.CreateChirpHandle,
			),
		),
	)
	mux.Handle(
		"GET /api/chirps",
		apiConfigMiddleware(
			handle.GetChirpsHandle,
		),
	)
	mux.Handle(
		"GET /api/chirps/{chirpID}",
		apiConfigMiddleware(
			handle.GetChirpHandle,
		),
	)
	mux.Handle(
		"DELETE /api/chirps/{chirpID}",
		apiConfigMiddleware(
			middleware.AuthorizationMiddleware(
				handle.DeleteChirpHandle,
			),
		),
	)
	mux.HandleFunc("POST /api/chirps/validate", handle.ValidateChirpHandle)

	mux.Handle("GET /admin/metrics", apiConfigMiddleware(handle.MetricsHandle))
	mux.Handle("POST /admin/reset", apiConfigMiddleware(handle.ResetHandle))
	mux.Handle(
		"/app/",
		metricsMiddleware(
			http.StripPrefix(
				"/app",
				http.FileServer(
					http.Dir("./assets"),
				),
			),
		),
	)

	mux.Handle("POST /api/polka/webhooks", apiConfigMiddleware(handle.PolkaWebHookHandle))
}

func main() {
	cfg := setupConfig()

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: mux,
	}
	setupRoutes(cfg, mux)

	log.Printf("Server is listening on %s...\n", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Starting the server failed!")
	}
}
