package handle

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/JarcauCristian/chirpy/internal/config"
	"github.com/JarcauCristian/chirpy/internal/database"
	"github.com/JarcauCristian/chirpy/internal/middleware"
)

type CreateChirpRequest struct {
	Body string `json:"body"`
}

type CreateChirpResponse struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Body      string `json:"body"`
	UserID    string `json:"user_id"`
}

func CreateChirpHandle(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)
	userID := r.Context().Value(middleware.UserIDKey).(uuid.UUID)

	log.Printf("userId: %s", userID)

	var request CreateChirpRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body."))
		return
	}

	chirp, err := cfg.DbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   request.Body,
		UserID: userID,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Chirp creation failed."))
		return
	}

	response, err := json.Marshal(CreateChirpResponse{
		ID:        chirp.ID.String(),
		CreatedAt: chirp.CreatedAt.Format(time.RFC3339),
		UpdatedAt: chirp.UpdatedAt.Format(time.RFC3339),
		Body:      chirp.Body,
		UserID:    userID.String(),
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Response creation failure."))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(response)
}

func GetChirpsHandle(w http.ResponseWriter, r *http.Request) {
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)

	authorID := r.URL.Query().Get("author_id")
	sort := r.URL.Query().Get("sort")

	var chirps []database.Chirp
	var err error
	if authorID != "" {
		id, parsingErr := uuid.Parse(authorID)
		if parsingErr != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Invalid author_id format."))
			return
		}
		chirps, err = cfg.DbQueries.GetChirpsByUserId(r.Context(), id)
	} else {
		chirps, err = cfg.DbQueries.GetChirps(r.Context())
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Chirp retrieval failed."))
		return
	}

	switch sort {
	case "desc":
		slices.Reverse(chirps)
	}

	var response []CreateChirpResponse
	for _, chirp := range chirps {
		response = append(response, CreateChirpResponse{
			ID:        chirp.ID.String(),
			CreatedAt: chirp.CreatedAt.Format(time.RFC3339),
			UpdatedAt: chirp.UpdatedAt.Format(time.RFC3339),
			Body:      chirp.Body,
			UserID:    chirp.UserID.String(),
		})
	}

	res, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func GetChirpHandle(w http.ResponseWriter, r *http.Request) {
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)

	chirpID := r.PathValue("chirpID")
	if chirpID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := uuid.Parse(chirpID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid Chirp ID."))
		return
	}

	chirp, err := cfg.DbQueries.GetChirp(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Chirp retrieval failed."))
		return
	}

	response, err := json.Marshal(CreateChirpResponse{
		ID:        chirp.ID.String(),
		CreatedAt: chirp.CreatedAt.Format(time.RFC3339),
		UpdatedAt: chirp.UpdatedAt.Format(time.RFC3339),
		Body:      chirp.Body,
		UserID:    chirp.UserID.String(),
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func DeleteChirpHandle(w http.ResponseWriter, r *http.Request) {
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)
	userID := r.Context().Value(middleware.UserIDKey).(uuid.UUID)

	chirpID := r.PathValue("chirpID")
	if chirpID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := uuid.Parse(chirpID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid Chirp ID."))
		return
	}

	chirp, err := cfg.DbQueries.GetChirp(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if userID != chirp.UserID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	cfg.DbQueries.DeleteChirp(r.Context(), id)
	w.WriteHeader(http.StatusNoContent)
}
