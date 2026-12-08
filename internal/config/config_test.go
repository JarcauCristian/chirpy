package config

import (
	"os"
	"testing"
)

func TestConfigDefaultPort(t *testing.T) {
	c := NewConfig()

	if c.Port != DefaultPort || c.DbQueries != nil || c.FileServerHits.Load() != 0 {
		t.Fatalf(
			"default expected default config values to be Port=%d; DbQueries=nil; FileServerHits=0, got Port=%d, DbQueries=%v, FileServerHits=%d",
			DefaultPort,
			c.Port, c.DbQueries, c.FileServerHits.Load(),
		)
	}
}

func TestConfigSetPortOutsideBoundsRaises(t *testing.T) {
	conf := NewConfig()

	cases := map[string]any{
		"zero_port":         0,
		"65536_port":        65536,
		"zero_string_port":  "0",
		"65536_string_port": "65536",
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := conf.SetPort(c, false)
			if err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestConfigSetPortFromEnv(t *testing.T) {
	cases := map[string]map[string]any{
		"with_env": map[string]any{
			"callback": func() {
				_ = os.Setenv(PortEnvKey, "8000")
			},
			"port":  8000,
			"error": false,
		},
		"without_env": map[string]any{
			"callback": func() {},
			"port":     DefaultPort,
			"error":    true,
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				_ = os.Unsetenv(PortEnvKey)
			}()

			conf := NewConfig()

			if conf.Port != DefaultPort {
				t.Fatalf("expected Port to be %d, got %d", DefaultPort, conf.Port)
			}

			callback, shouldError, port := c["callback"], c["error"], c["port"]
			cb := callback.(func())
			cb()

			t.Log("PORT ENV:", os.Getenv(PortEnvKey))
			err := conf.SetPort("", true)
			if shouldError.(bool) && err == nil {
				t.Fatalf("expected an error and got none")
			}

			if !shouldError.(bool) && err != nil {
				t.Fatalf("expected no errors and got err=%s", err.Error())
			}

			if conf.Port != port.(int) {
				t.Fatalf("expected Port to be %d, got %d", port.(int), conf.Port)
			}
		})
	}
}

func TestConfigSetDbQueries(t *testing.T) {
	conf := NewConfig()
	err := conf.SetDbQueries("postgres://postgres@local:5432", false)
	if err == nil {
		t.Fatalf("expected an error, got err=%s", err.Error())
	}
}
