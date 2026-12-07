package handle

import (
	"encoding/json"
	"net/http"
	"regexp"
)

var (
	profaneRe = regexp.MustCompile("(?i)^(kerfuffle|sharbert|fornax)$")
	tokenRe   = regexp.MustCompile("[^ ]+")
)

type validationRequest struct {
	Body string `json:"body"`
}

type validationResponse struct {
	Error       string `json:"error,omitempty"`
	CleanedBody string `json:"cleaned_body,omitempty"`
}

func (v validationResponse) sendErrorResponse(w http.ResponseWriter, errMsg string) {
	v.Error = errMsg
	data, err := json.Marshal(&v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusBadRequest)
	w.Write(data)
}

func (v validationResponse) sendValidResponse(w http.ResponseWriter, body string) {
	v.CleanedBody = cleanBody(body)
	data, err := json.Marshal(&v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func cleanBody(body string) string {
	return tokenRe.ReplaceAllStringFunc(body, func(w string) string {
		if profaneRe.MatchString(w) {
			return "****"
		}
		return w
	})
}

func ValidateChirpHandle(w http.ResponseWriter, r *http.Request) {
	var parameters validationRequest
	response := validationResponse{}
	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&parameters); err != nil {
		response.sendErrorResponse(w, "Something went wrong")
		return
	}

	if len(parameters.Body) > 140 {
		response.sendErrorResponse(w, "Chirp is too long")
		return
	}

	response.sendValidResponse(w, parameters.Body)
}
