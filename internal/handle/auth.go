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
)

func LoginHandle(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var request UserRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body."))
		return
	}

	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)
	user, err := cfg.DbQueries.GetUserByEmail(r.Context(), request.Email)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("invalid email or password"))
		return
	}

	ok, err := auth.CheckPassword(request.Password, user.HashedPassword)
	if err != nil || !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("invalid email or password"))
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.TokenSecret, auth.AccessTokenTTL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("authentication failed"))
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
		w.Write([]byte("authentication failed"))
		return
	}

	response, err := json.Marshal(
		UserResponse{
			ID:           user.ID.String(),
			CreatedAt:    user.CreatedAt.Time.Format(time.RFC3339),
			UpdatedAt:    user.UpdatedAt.Time.Format(time.RFC3339),
			Email:        user.Email,
			Token:        token,
			RefreshToken: refreshToken,
		},
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Response creation failure."))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(response)
}
