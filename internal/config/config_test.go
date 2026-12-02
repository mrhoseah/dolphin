package config

import (
	"strings"
	"testing"
)

const strong = "0123456789abcdefghijklmnopqrstuvwxyzABCD"

func prodConfig() *Config {
	c := &Config{}
	c.App.Environment = "production"
	c.App.Key = strong
	c.JWT.Secret = strong
	return c
}

func TestValidateAllowsPlaceholdersOutsideProduction(t *testing.T) {
	c := &Config{}
	c.App.Environment = "development"
	c.JWT.Secret = "your-secret-key"
	if err := c.Validate(); err != nil {
		t.Fatalf("development config should be accepted, got %v", err)
	}
}

func TestValidateAcceptsStrongProductionSecrets(t *testing.T) {
	if err := prodConfig().Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
}

func TestValidateRejectsInsecureProductionSecrets(t *testing.T) {
	cases := map[string]func(*Config){
		"placeholder jwt":     func(c *Config) { c.JWT.Secret = "your-secret-key" },
		"empty app key":       func(c *Config) { c.App.Key = "" },
		"short app key":       func(c *Config) { c.App.Key = "short" },
		"placeholder auth":    func(c *Config) { c.Auth.JWTSecret = "your-jwt-secret-key" },
		"placeholder session": func(c *Config) { c.Session.Key = "your-session-key-here" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c := prodConfig()
			mutate(c)
			err := c.Validate()
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), "production") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
