// Package config reads the service configuration from the environment.
//
// There are no configuration files or flags. Every value is checked at
// startup, so a bad setting stops the service with a message that names the
// variable instead of failing later.
//
// Error messages may quote the values of the variables read here because none
// of them is secret. Secrets added later must never be quoted.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"path/filepath"
	"strings"
)

// Environment variables read by Load.
const (
	EnvListen   = "MYRIS_LISTEN"
	EnvDB       = "MYRIS_DB"
	EnvLogLevel = "MYRIS_LOG_LEVEL"
)

// DefaultListen is the listen address used when MYRIS_LISTEN is not set.
const DefaultListen = "127.0.0.1:8090"

// maxSocketPath is the longest unix socket path Linux accepts: sun_path holds
// 108 bytes, including the terminating NUL.
const maxSocketPath = 107

// Config is the validated service configuration.
type Config struct {
	Listen   Listen
	DBPath   string
	LogLevel slog.Level
}

// Listen is where the HTTP server accepts connections.
type Listen struct {
	Network string // "unix" or "tcp"
	Address string // socket path for "unix", loopback IP and port for "tcp"
}

// String returns the address in the form MYRIS_LISTEN accepts.
func (l Listen) String() string {
	if l.Network == "unix" {
		return "unix:" + l.Address
	}
	return l.Address
}

// Load reads the configuration through getenv (os.Getenv in production) and
// validates it. An empty variable counts as unset. All problems are reported
// together.
func Load(getenv func(string) string) (Config, error) {
	var (
		cfg  Config
		errs []error
		err  error
	)
	if cfg.Listen, err = parseListen(getenv(EnvListen)); err != nil {
		errs = append(errs, err)
	}
	if cfg.DBPath, err = parseDBPath(getenv(EnvDB)); err != nil {
		errs = append(errs, err)
	}
	if cfg.LogLevel, err = parseLogLevel(getenv(EnvLogLevel)); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}

// parseListen parses a MYRIS_LISTEN value: "unix:/absolute/path" for a unix
// socket, or a loopback TCP address, "127.0.0.1:PORT" or "[::1]:PORT". Every
// other address is refused, so the service can never listen on a public
// interface. An empty value means DefaultListen.
func parseListen(s string) (Listen, error) {
	if s == "" {
		s = DefaultListen
	}
	if path, ok := strings.CutPrefix(s, "unix:"); ok {
		return parseSocketPath(s, path)
	}

	ap, err := netip.ParseAddrPort(s)
	if err != nil {
		return Listen{}, fmt.Errorf("%s=%q: want unix:/absolute/path, 127.0.0.1:PORT or [::1]:PORT", EnvListen, s)
	}
	if ip := ap.Addr(); ip != netip.AddrFrom4([4]byte{127, 0, 0, 1}) && ip != netip.IPv6Loopback() {
		return Listen{}, fmt.Errorf("%s=%q: only 127.0.0.1 and [::1] are allowed; the service must not listen on a public interface", EnvListen, s)
	}
	if ap.Port() == 0 {
		return Listen{}, fmt.Errorf("%s=%q: the port must be between 1 and 65535", EnvListen, s)
	}
	return Listen{Network: "tcp", Address: ap.String()}, nil
}

func parseSocketPath(value, path string) (Listen, error) {
	switch {
	case !filepath.IsAbs(path):
		return Listen{}, fmt.Errorf("%s=%q: the socket path must be absolute", EnvListen, value)
	case filepath.Clean(path) != path:
		return Listen{}, fmt.Errorf("%s=%q: the socket path must be clean (no \".\" or \"..\" elements, repeated or trailing slashes)", EnvListen, value)
	case len(path) > maxSocketPath:
		return Listen{}, fmt.Errorf("%s=%q: the socket path is longer than %d bytes", EnvListen, value, maxSocketPath)
	}
	return Listen{Network: "unix", Address: path}, nil
}

func parseDBPath(path string) (string, error) {
	switch {
	case path == "":
		return "", fmt.Errorf("%s is required: set it to the absolute path of the SQLite database file", EnvDB)
	case !filepath.IsAbs(path):
		return "", fmt.Errorf("%s=%q: the database path must be absolute", EnvDB, path)
	case filepath.Clean(path) != path:
		return "", fmt.Errorf("%s=%q: the database path must be clean (no \".\" or \"..\" elements, repeated or trailing slashes)", EnvDB, path)
	case strings.ContainsRune(path, '?'):
		// The SQLite driver reads everything after the first '?' as options.
		return "", fmt.Errorf("%s=%q: the database path must not contain '?'", EnvDB, path)
	}
	return path, nil
}

func parseLogLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("%s=%q: want debug, info, warn or error", EnvLogLevel, s)
}
