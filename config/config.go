package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Root      string          `toml:"root"`
	Editor    string          `toml:"editor"`
	Dashboard DashboardConfig `toml:"dashboard"`
	Focus     FocusConfig     `toml:"focus"`
	Weeks     WeeksConfig     `toml:"weeks"`
	Sync      SyncConfig      `toml:"sync"`
	Widgets   []Widget        `toml:"widget"`
}

type DashboardConfig struct {
	DueSoonDays   int `toml:"due_soon_days"`
	MaxNow        int `toml:"max_now"`        // 0 = unlimited
	MaxNext       int `toml:"max_next"`       // 0 = unlimited
	StaleWarnDays int `toml:"stale_warn_days"`
	StaleCritDays int `toml:"stale_critical_days"`
}

type FocusConfig struct {
	// DefaultTimeout: "0"/"" = reset at end of day; else a Go duration ("3h", "90m").
	DefaultTimeout string `toml:"default_timeout"`
}

type WeeksConfig struct {
	Enabled bool `toml:"enabled"`
}

type SyncConfig struct {
	SymlinkAgents bool   `toml:"symlink_agents"`
	ArchiveBy     string `toml:"archive_by"` // month | quarter | year
}

// Widget samples `Pick` random files from `Path` and shows their titles on the
// dashboard.
type Widget struct {
	Title string `toml:"title"`
	Path  string `toml:"path"`
	Pick  int    `toml:"pick"`
}

func Defaults() Config {
	return Config{
		Root:      "~/notes/tk",
		Editor:    "nvim",
		Dashboard: DashboardConfig{DueSoonDays: 3, MaxNow: 5, MaxNext: 5, StaleWarnDays: 21, StaleCritDays: 45},
		Focus:     FocusConfig{DefaultTimeout: "0"},
		Weeks:     WeeksConfig{Enabled: true},
		Sync:      SyncConfig{SymlinkAgents: true, ArchiveBy: "month"},
	}
}

func Path() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "tk", "config.toml")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "tk", "config.toml")
}

// Load reads config, starting from Defaults so any key absent from the file
// keeps its default (BurntSushi only assigns keys present in the TOML).
func Load() (*Config, error) {
	cfg := Defaults()
	data, err := os.ReadFile(Path())
	if err != nil {
		if os.IsNotExist(err) {
			cfg.Root = ExpandHome(cfg.Root)
			return &cfg, nil
		}
		return nil, err
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Editor == "" {
		cfg.Editor = "nvim"
	}
	if cfg.Sync.ArchiveBy == "" {
		cfg.Sync.ArchiveBy = "month"
	}
	cfg.Root = ExpandHome(cfg.Root)
	for i := range cfg.Widgets {
		cfg.Widgets[i].Path = ExpandHome(cfg.Widgets[i].Path)
	}
	return &cfg, nil
}

// FocusTimeout returns the configured default focus duration; ok=false means
// "no rolling timeout, just reset at end of day".
func (c *Config) FocusTimeout() (time.Duration, bool) {
	s := strings.TrimSpace(c.Focus.DefaultTimeout)
	if s == "" || s == "0" {
		return 0, false
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, false
	}
	return d, true
}

// ArchiveSubdir is the month/quarter/year bucket a task archived at t lands in.
func (c *Config) ArchiveSubdir(t time.Time) string {
	switch c.Sync.ArchiveBy {
	case "year":
		return t.Format("2006")
	case "quarter":
		return fmt.Sprintf("%d-Q%d", t.Year(), (int(t.Month())-1)/3+1)
	default:
		return t.Format("2006-01")
	}
}

func Init() (string, error) {
	p := Path()
	if _, err := os.Stat(p); err == nil {
		return p, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return "", err
	}
	return p, os.WriteFile(p, []byte(sampleConfig), 0644)
}

const sampleConfig = `root   = "~/notes/tk"
editor = "nvim"

[dashboard]
due_soon_days = 3
max_now       = 5
max_next      = 5

[focus]
default_timeout = "0"   # "0" = reset end of day; or "3h", "90m"

[weeks]
enabled = true

[sync]
symlink_agents = true
archive_by     = "month"   # month | quarter | year

# [[widget]]
# title = "Thoughts"
# path  = "~/notes/thoughts"
# pick  = 5
`

func ExpandHome(path string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func CollapseHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return "~/" + strings.TrimPrefix(path, home+string(os.PathSeparator))
	}
	return path
}
