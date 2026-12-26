package handle

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/JarcauCristian/chirpy/internal/auth"
	"github.com/JarcauCristian/chirpy/internal/config"
	"github.com/JarcauCristian/chirpy/internal/middleware"
)

func PolkaWebHookHandle(w http.ResponseWriter, r *http.Request) {
	cfg := r.Context().Value(middleware.ConfigKey).(*config.Config)

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if apiKey != cfg.PolkaKey {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	defer r.Body.Close()
	var request struct {
		Event string            `json:"event"`
		Data  map[string]string `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body."))
		return
	}

	if request.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, ok := request.Data["user_id"]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	id, err := uuid.Parse(userID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	rows, err := cfg.DbQueries.MakeChirpyRedByUserId(r.Context(), id)
	if rows == 0 {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
