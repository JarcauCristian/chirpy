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

var ErrPortOutsideRange = errors.New("the port is outside of the standard TCP/UDP port range (1, 65535)")

type RawPort interface {
	string | int
}

type Config struct {
	Port           int
	DbQueries      *database.Queries 
	FileServerHits atomic.Int32
}

func NewConfig() Config {
	return Config{
		Port: 8080,
	}
}

func (c *Config) SetPort[T RawPort](port T, fromEnv bool) error {
	if fromEnv {
		p, err := parseStringPort(os.Getenv("PORT"))
		if err != nil {
			return err
		}
		c.Port = p
		return nil
	}
	
	switch v := any(port).(type) {
	case int:
		if v < 1 || v > 65536 {
			return ErrPortOutsideRange
		}
		c.Port = v
	case string:
		p, err := parseStringPort(v)
		if err != nil {
			return err
		}
		c.Port = p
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

func parseStringPort(port string) (int, error) {
	p, err := strconv.Atoi(port)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: err=%s", port, err.Error())
	}

	if p < 1 || p > 65536 {
		return 0, ErrPortOutsideRange
	}

	return p, nil
}
