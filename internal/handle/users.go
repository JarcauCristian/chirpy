package handle

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/JarcauCristian/chirpy/internal/auth"
	"github.com/JarcauCristian/chirpy/internal/config"
	"github.com/JarcauCristian/chirpy/internal/database"
	"github.com/JarcauCristian/chirpy/internal/middleware"
	"github.com/google/uuid"
)

type UserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID           string `json:"id"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	Email        string `json:"email"`
	IsChirpyRed  bool   `json:"is_chirpy_red"`
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

func CreateUserHandle(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var request UserRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body."))
		return
	}

	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)

	hashedPassword, err := auth.HashPassword(request.Password)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User creation failed."))
		return
	}

	user, err := cfg.DbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          request.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User creation failed."))
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.TokenSecret, time.Hour)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User creation failed."))
		return
	}

	refreshToken := auth.MakeRefreshToken()
	_, err = cfg.DbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:  refreshToken,
		UserID: user.ID,
		ExpiresAt: sql.NullTime{
			Time:  time.Now().Add(auth.RefreshTokenTTL),
			Valid: true,
		},
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User creation failed."))
		return
	}

	response, err := json.Marshal(
		UserResponse{
			ID:           user.ID.String(),
			CreatedAt:    user.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:    user.UpdatedAt.Time.Format(time.RFC3339),
			Email:        user.Email,
			IsChirpyRed:  user.IsChirpyRed,
			Token:        token,
			RefreshToken: refreshToken,
		},
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Response creation failure."))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(response)
}

func UpdateUserHandle(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)
	userID := r.Context().Value(middleware.UserIDKey).(uuid.UUID)

	var request UserRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body."))
		return
	}

	hashedPassword, err := auth.HashPassword(request.Password)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User update failed."))
		return
	}

	user, err := cfg.DbQueries.UpdateUser(r.Context(), database.UpdateUserParams{
		ID:             userID,
		Email:          request.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User update failed."))
		return
	}

	response, err := json.Marshal(UserResponse{
		ID:          user.ID.String(),
		CreatedAt:   user.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Time.Format(time.RFC3339),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("User update failed."))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(response)
}
