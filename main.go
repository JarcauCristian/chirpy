package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/JarcauCristian/chirpy/internal/config"
	"github.com/JarcauCristian/chirpy/internal/handle"
	// "github.com/JarcauCristian/chirpy/internal/handle"
)

func parseArgs(args []string) (config.Config, error) {
	idx := 1
	c := config.NewConfig()

	for idx < len(args)-1 {
		if args[idx] == "--port" {
			if err := c.SetPort(args[idx+1]); err != nil {
				return config.Config{}, err
			}
			idx += 1
		}
		idx += 1
	}

	return c, nil
}

func main() {
	config, err := parseArgs(os.Args)
	if err != nil {
		log.Fatalf("Failed to build the configuration from the arguments: err=%s", err.Error())
	}

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Port),
		Handler: mux,
	}

	mux.HandleFunc("GET /healthz", handle.HealthzHandle)
	mux.Handle(
		"/app/",
		http.StripPrefix(
			"/app",
			http.FileServer(
				http.Dir("./assets"),
			),
		),
	)

	log.Printf("Server is listening on %s...\n", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Starting the server failed!")
	}
}
