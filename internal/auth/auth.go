package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	AccessTokenTTL  = time.Hour
	RefreshTokenTTL = 60 * 24 * time.Hour
)

func stripPrefixOrError(header string, prefix string) (string, error) {
	token, ok := strings.CutPrefix(header, prefix)
	if !ok {
		return "", fmt.Errorf("the header value is malformed: %s", header)
	}

	trimmed := strings.Trim(token, " ")

	if trimmed == "" {
		return "", fmt.Errorf("the token is empty")
	}

	return trimmed, nil
}

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("password cannot be empty")
	}

	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func GetBearerToken(headers http.Header) (string, error) {
	authorizationValue := headers.Get("Authorization")
	if authorizationValue == "" {
		return "", errors.New("there is no 'Authorization' header present")
	}

	return stripPrefixOrError(authorizationValue, "Bearer ")
}

func GetAPIKey(headers http.Header) (string, error) {
	authorizationValue := headers.Get("Authorization")
	if authorizationValue == "" {
		return "", errors.New("there is no 'Authorization' header present")
	}

	return stripPrefixOrError(authorizationValue, "ApiKey ")
}

func CheckPassword(password, hash string) (bool, error) {
	if password == "" || hash == "" {
		return false, fmt.Errorf("password or hash cannot be empty")
	}

	match, _, err := argon2id.CheckHash(password, hash)
	return match, err
}

func MakeRefreshToken() string {
	secret := make([]byte, 32)
	rand.Read(secret)
	return hex.EncodeToString(secret)
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}

	userID, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}

	return uuid.Parse(userID)
}
