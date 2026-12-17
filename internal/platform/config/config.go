// Package config reads a service's settings from its environment, once, at startup.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// config is everything a Pulse service reads from its environment.

type Config struct {
	Service 			string // identity, monitor, billing
	Env 				string // dev or prod
	HTTPAddr 			string // host:port for HTTP server
	DatabaseURL 		string // Postgres connection string
	LogLevel 			slog.Level // debug, info, warn, error
	ShutdownTimeout 	time.Duration // how long to wait for graceful shutdown
}

// Load reads one service's configuration through the getenv. On a laptop everything has a default,
// and in prod the database URL must be set
func Load(service, addr string, getenv func(string) string) (Config, error) {
	c := Config{
		Service: 		service,
		Env: 			or(getenv("PULSE_ENV"), "dev"),
		HTTPAddr: 		or(getenv("PULSE_HTTP_ADDR"), addr),
		DatabaseURL: 	getenv("PULSE_DATABASE_URL"),
	}
	var errs []error
	if err := c.LogLevel.UnmarshalText([]byte(or(getenv("PULSE_LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("PULSE_LOG_LEVEL: %v", err))
	}
	d, err := time.ParseDuration(or(getenv("PULSE_SHUTDOWN_TIMEOUT"), "10s"))
	if err != nil {
		errs = append(errs, fmt.Errorf("PULSE_SHUTDOWN_TIMEOUT: %v", err))
	}
	c.ShutdownTimeout = d
	switch c.Env {
	case "dev":
		c.DatabaseURL = or(c.DatabaseURL, "postgres://pulse:pulse@localhost:5432/"+service)
	case "prod":
		if c.DatabaseURL == "" {
			errs = append(errs, fmt.Errorf("PULSE_DATABASE_URL required in prod"))
		}
	default:
		errs = append(errs, fmt.Errorf("PULSE_ENV: %q is not dev or prod", c.Env))
	}
	return c, errors.Join(errs...)
}

// or returns v, or def when v is empty.
func or(v, def string) string {
	if v == "" {
		return def // default
	}
	return v // value from environment
}