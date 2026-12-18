package config

import (
	"log/slog"
	"strings"
	"testing"
)

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{EnvDB: "/var/lib/myris/myris.db"}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Config{
		Listen:   Listen{Network: "tcp", Address: "127.0.0.1:8090"},
		DBPath:   "/var/lib/myris/myris.db",
		LogLevel: slog.LevelInfo,
	}
	if cfg != want {
		t.Fatalf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadAllSet(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		EnvListen:   "unix:/run/myris/api.sock",
		EnvDB:       "/var/lib/myris/myris.db",
		EnvLogLevel: "debug",
	}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Config{
		Listen:   Listen{Network: "unix", Address: "/run/myris/api.sock"},
		DBPath:   "/var/lib/myris/myris.db",
		LogLevel: slog.LevelDebug,
	}
	if cfg != want {
		t.Fatalf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	_, err := Load(env(map[string]string{
		EnvListen:   "0.0.0.0:8090",
		EnvLogLevel: "verbose",
	}))
	if err == nil {
		t.Fatal("Load succeeded, want an error")
	}
	for _, name := range []string{EnvListen, EnvDB, EnvLogLevel} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s:\n%v", name, err)
		}
	}
}

func TestParseListen(t *testing.T) {
	valid := []struct {
		in   string
		want Listen
	}{
		{"", Listen{"tcp", "127.0.0.1:8090"}},
		{"127.0.0.1:8090", Listen{"tcp", "127.0.0.1:8090"}},
		{"127.0.0.1:1", Listen{"tcp", "127.0.0.1:1"}},
		{"127.0.0.1:65535", Listen{"tcp", "127.0.0.1:65535"}},
		{"[::1]:8090", Listen{"tcp", "[::1]:8090"}},
		{"unix:/run/myris/api.sock", Listen{"unix", "/run/myris/api.sock"}},
		{"unix:/" + strings.Repeat("s", maxSocketPath-1), Listen{"unix", "/" + strings.Repeat("s", maxSocketPath-1)}},
	}
	for _, tc := range valid {
		got, err := parseListen(tc.in)
		if err != nil {
			t.Errorf("parseListen(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseListen(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}

	invalid := []string{
		// Not loopback, or not an IP literal.
		"0.0.0.0:8090",
		":8090",
		"[::]:8090",
		"192.0.2.10:8090",
		"127.0.0.2:8090",
		"[::ffff:127.0.0.1]:8090",
		"[::1%lo]:8090",
		"localhost:8090",
		// Malformed.
		"127.0.0.1",
		"127.0.0.1:",
		"127.0.0.1:0",
		"127.0.0.1:65536",
		"127.0.0.1:http",
		"::1:8090",
		"tcp://127.0.0.1:8090",
		" 127.0.0.1:8090",
		"127.0.0.1:8090 ",
		// Unix sockets.
		"unix:",
		"unix:api.sock",
		"unix:@abstract",
		"unix:/run/myris/../api.sock",
		"unix:/run//myris/api.sock",
		"unix:/run/myris/",
		"unix:/" + strings.Repeat("s", maxSocketPath),
	}
	for _, in := range invalid {
		got, err := parseListen(in)
		if err == nil {
			t.Errorf("parseListen(%q) = %+v, want an error", in, got)
			continue
		}
		if !strings.Contains(err.Error(), EnvListen) {
			t.Errorf("parseListen(%q) error does not name %s: %v", in, EnvListen, err)
		}
	}
}

func TestListenString(t *testing.T) {
	for _, in := range []string{"127.0.0.1:8090", "[::1]:8090", "unix:/run/myris/api.sock"} {
		l, err := parseListen(in)
		if err != nil {
			t.Fatalf("parseListen(%q): %v", in, err)
		}
		if got := l.String(); got != in {
			t.Errorf("parseListen(%q).String() = %q", in, got)
		}
	}
}

func TestParseDBPath(t *testing.T) {
	if got, err := parseDBPath("/var/lib/myris/myris.db"); err != nil || got != "/var/lib/myris/myris.db" {
		t.Errorf("parseDBPath(valid) = %q, %v", got, err)
	}
	for _, in := range []string{
		"",
		"myris.db",
		"./myris.db",
		"/var/lib/myris/../myris.db",
		"/var/lib//myris.db",
		"/var/lib/myris/",
		"/var/lib/myris/myris.db?mode=ro",
		"file:/var/lib/myris/myris.db",
		":memory:",
	} {
		if _, err := parseDBPath(in); err == nil {
			t.Errorf("parseDBPath(%q) succeeded, want an error", in)
		} else if !strings.Contains(err.Error(), EnvDB) {
			t.Errorf("parseDBPath(%q) error does not name %s: %v", in, EnvDB, err)
		}
	}
}

func TestParseLogLevel(t *testing.T) {
	valid := map[string]slog.Level{
		"":      slog.LevelInfo,
		"info":  slog.LevelInfo,
		"debug": slog.LevelDebug,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
		"DEBUG": slog.LevelDebug,
	}
	for in, want := range valid {
		if got, err := parseLogLevel(in); err != nil || got != want {
			t.Errorf("parseLogLevel(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"verbose", "warning", "trace", "info ", "-4"} {
		if _, err := parseLogLevel(in); err == nil {
			t.Errorf("parseLogLevel(%q) succeeded, want an error", in)
		}
	}
}
