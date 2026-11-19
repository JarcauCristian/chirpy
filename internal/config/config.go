package config

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrPortOutsideRange = errors.New("the port is outside of the standard TCP/UDP port range (1, 65535)")

type RawPort interface {
	string | int
}

type Config struct {
	Port int
}

func NewConfig() Config {
	return Config{
		Port: 8080,
	}
}

func (c *Config) SetPort[T RawPort](port T) error {
	switch v := any(port).(type) {
	case int:
		if v < 1 || v > 65536 {
			return ErrPortOutsideRange
		}
		c.Port = v
	case string:
		p, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("invalid port %q: err=%s", v, err.Error())
		}

		if p < 1 || p > 65536 {
			return ErrPortOutsideRange
		}
		c.Port = p
	}
	return nil
}
