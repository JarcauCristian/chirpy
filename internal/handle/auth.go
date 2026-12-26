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

	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func RefreshTokenHandle(w http.ResponseWriter, r *http.Request) {
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	stored, err := cfg.DbQueries.GetUserByRefreshToken(r.Context(), refreshToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if stored.RevokedAt.Valid || stored.ExpiresAt.Time.Before(time.Now()) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	token, err := auth.MakeJWT(stored.UserID, cfg.TokenSecret, auth.AccessTokenTTL)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("token refresh failed"))
		return
	}

	response := struct {
		Token string `json:"token"`
	}{
		Token: token,
	}

	res, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("response creation failed"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func RevokeRefreshTokenHandle(w http.ResponseWriter, r *http.Request) {
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	rows, err := cfg.DbQueries.RevokeRefreshToken(r.Context(), refreshToken)
	if rows == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("revocation failed"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
