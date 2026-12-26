package config

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/JarcauCristian/chirpy/internal/database"
)

const (
	DefaultPort = 8080
	PortEnvKey  = "PORT"
)

var ErrPortOutsideRange = errors.New("the port is outside of the standard TCP/UDP port range (1, 65535)")

type Config struct {
	Port           int
	DbQueries      *database.Queries
	FileServerHits atomic.Int32
	TokenSecret    string
	PolkaKey       string
}

func NewConfig() Config {
	return Config{
		Port: DefaultPort,
	}
}

func (c *Config) SetPort(port any, fromEnv bool) error {
	if fromEnv {
		p, err := parseStringPort(os.Getenv(PortEnvKey))
		if err != nil {
			return err
		}
		c.Port = p
		return nil
	}

	switch v := port.(type) {
	case int:
		if !isValidPort(v) {
			return ErrPortOutsideRange
		}
		c.Port = v
	case string:
		p, err := parseStringPort(v)
		if err != nil {
			return err
		}
		c.Port = p
	default:
		return fmt.Errorf("port type can be only string or int, got %T", v)
	}
	return nil
}

func (c *Config) SetDbQueries(dbUrl string, fromEnv bool) error {
	var url string
	if fromEnv {
		url = os.Getenv("DB_URL")
	} else {
		url = dbUrl
	}

	log.Println("Connecting to database...")

	db, err := sql.Open("postgres", url)
	if err != nil {
		return err
	}
	c.DbQueries = database.New(db)
	return nil
}

func (c *Config) SetTokenSecret(tokenSecret string, fromEnv bool) error {
	secret := tokenSecret
	if fromEnv {
		secret = os.Getenv("TOKEN_SECRET")
	}

	if secret == "" {
		return errors.New("the token secret cannot be empty")
	}

	c.TokenSecret = secret
	return nil
}

func (c *Config) SetPolkaKey(polkaKey string, fromEnv bool) error {
	key := polkaKey
	if fromEnv {
		key = os.Getenv("POLKA_KEY")
	}

	if key == "" {
		return errors.New("Polka key cannot be empty")
	}

	c.PolkaKey = key
	return nil
}

func parseStringPort(port string) (int, error) {
	p, err := strconv.Atoi(port)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: err=%s", port, err.Error())
	}

	if !isValidPort(p) {
		return 0, ErrPortOutsideRange
	}

	return p, nil
}

func isValidPort(port int) bool {
	return port > 0 && port < 65536
}
