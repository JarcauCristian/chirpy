package auth

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

type bearerTokenCase struct {
	Token      string
	ShouldFail bool
}

func createAuthorizationHTTPHeaderFromString(token string) http.Header {
	headers := http.Header{}
	headers.Add("Authorization", token)
	return headers
}

func TestHashPasswordFailsWhenEmpty(t *testing.T) {
	_, err := HashPassword("")
	if err == nil {
		t.Fatal("now error was raised for an empty password")
	}
}

func TestGetBearerToken(t *testing.T) {
	cases := map[string]bearerTokenCase{
		"correct_token": {
			Token:      "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: false,
		},
		"lower_case_bearer": {
			Token:      "bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: true,
		},
		"no_spaces": {
			Token:      "BearereyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: true,
		},
		"malformed_token": {
			Token:      "Beare eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: true,
		},
		"incorrect_token": {
			Token:      "this ain't no token",
			ShouldFail: true,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			headers := createAuthorizationHTTPHeaderFromString(c.Token)
			token, err := GetBearerToken(headers)
			if c.ShouldFail && err == nil {
				t.Fatalf("expected an error for token '%s', got none", c.Token)
			}

			if len(token) == 0 && err == nil {
				t.Fatalf("expected an error for a zero length token")
			}
		})
	}
}

func TestGetAPIKeyNoAuthorizationHeader(t *testing.T) {
	headers := http.Header{}

	_, err := GetAPIKey(headers)
	if err == nil {
		t.Fatal("expected an error when there is no 'Authorization' header present")
	}
}

func TestGetAPIKey(t *testing.T) {
	cases := map[string]bearerTokenCase{
		"correct_token": {
			Token:      "ApiKey eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: false,
		},
		"lower_case_api_key": {
			Token:      "apikey eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: true,
		},
		"no_spaces": {
			Token:      "ApiKeyeyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: true,
		},
		"malformed_token": {
			Token:      "ApiKe eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWUsImlhdCI6MTUxNjIzOTAyMn0.KMUFsIDTnFmyG3nMiGM6H9FNFUROf3wh7SmqJp-QV30",
			ShouldFail: true,
		},
		"incorrect_token": {
			Token:      "this ain't no token",
			ShouldFail: true,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			headers := createAuthorizationHTTPHeaderFromString(c.Token)
			token, err := GetAPIKey(headers)
			if c.ShouldFail && err == nil {
				t.Fatalf("expected an error for token '%s', got none", c.Token)
			}

			if len(token) == 0 && err == nil {
				t.Fatalf("expected an error for a zero length token")
			}
		})
	}
}

func TestGetBearerTokenNoAuthorizationHeader(t *testing.T) {
	headers := http.Header{}

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatal("expected an error when there is no 'Authorization' header present")
	}
}

func TestHashPasswordDifferentPasswords(t *testing.T) {
	cases := map[string]string{
		"20_chars_password":     "123456789101112131415",
		"password_with_symbols": "h@Sh_p@ssW0rd",
		"10_chars_password":     "this__pass",
		"100_chars_password":    strings.Repeat("*", 100),
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			hash, err := HashPassword(c)
			if err != nil || hash == "" {
				t.Fatalf("test %s failed: err=%s", name, err.Error())
			}
		})
	}
}

func TestCheckPasswordFailsWhenEmpty(t *testing.T) {
	cases := map[string][]string{
		"password_empty": {"", "4a7d60753a"},
		"hash_empty":     {"this_is_a_password", ""},
		"both_empty":     {"", ""},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ok, err := CheckPassword(c[0], c[1])
			if err == nil || ok {
				t.Fatal("now error was raised for an empty password or hash")
			}
		})
	}
}

func TestCheckPasswordWorks(t *testing.T) {
	password := "this_is_a_password"
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		t.Fatalf("test setup failed: err=%s", err.Error())
	}

	cases := map[string]map[string]any{
		"password_matches_the_hash": {
			"password": password,
			"hash":     hash,
			"matches":  true,
		},
		"password_does_not_match": {
			"password": password[1:],
			"hash":     hash,
			"matches":  false,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ok, err := CheckPassword(c["password"].(string), c["hash"].(string))
			if err != nil {
				t.Fatalf("expected success, got err=%s", err.Error())
			}

			if ok != c["matches"].(bool) {
				t.Fatalf("expected %t, got %t", c["matches"].(bool), ok)
			}
		})
	}
}

func TestMakeJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := rand.Text()

	token, err := MakeJWT(userID, tokenSecret, 5*time.Second)
	if err != nil {
		t.Fatalf("JWT creation failed: err=%s", err.Error())
	}

	t.Logf("the token is %s", token)
}

func TestValidateJWTSucceeds(t *testing.T) {
	userID := uuid.New()
	tokenSecret := rand.Text()

	token, err := MakeJWT(userID, tokenSecret, 5*time.Second)
	if err != nil {
		t.Fatalf("JWT creation failed: err=%s", err.Error())
	}

	parsedUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("expected success, got err=%s", err.Error())
	}

	if userID != parsedUserID {
		t.Fatalf("expected userID to be %s, got %s", userID.String(), parsedUserID.String())
	}

	t.Logf("the user id is %s", parsedUserID.String())
}

func TestValidateJWTFailsWhenTokenIsExpired(t *testing.T) {
	userID := uuid.New()
	tokenSecret := rand.Text()

	token, err := MakeJWT(userID, tokenSecret, 5*time.Second)
	if err != nil {
		t.Fatalf("JWT creation failed: err=%s", err.Error())
	}

	time.Sleep(6 * time.Second)

	_, err = ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Fatal("expected the validation to fail")
	}

	t.Logf("expiration error is %s", err.Error())
}

func TestValidateJWTFailsForUnknownTokenSecret(t *testing.T) {
	userID := uuid.New()
	tokenSecret := rand.Text()

	token, err := MakeJWT(userID, tokenSecret, 5*time.Second)
	if err != nil {
		t.Fatalf("JWT creation failed: err=%s", err.Error())
	}

	_, err = ValidateJWT(token, "not_that_random")
	if err == nil {
		t.Fatal("expected the validation to fail")
	}

	t.Logf("unknown secret key error is %s", err.Error())
}
