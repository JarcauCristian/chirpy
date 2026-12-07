package auth

import (
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

func TestHashPasswordFailsWhenEmpty(t *testing.T) {
	_, err := HashPassword("")
	if err == nil {
		t.Fatal("now error was raised for an empty password")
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
