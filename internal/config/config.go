package config

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// lookupUser resolves a username to a user record.
// It is a package-level variable so tests can replace it with a fake.
var lookupUser = user.Lookup

// Config holds all user-configurable thresholds.
type Config struct {
	PacmanKeep    int      `yaml:"pacman_keep"`
	AptCleanMode  string   `yaml:"apt_clean_mode"`
	CacheMaxDays  int      `yaml:"cache_max_days"`
	JournalMaxAge string   `yaml:"journal_max_age"`
	TmpMaxDays    int      `yaml:"tmp_max_days"`
	SkipCleaners  []string `yaml:"skip"`
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		PacmanKeep:    2,
		AptCleanMode:  "autoclean",
		CacheMaxDays:  30,
		JournalMaxAge: "2weeks",
		TmpMaxDays:    7,
	}
}

// Load reads a YAML config file and merges it over defaults.
// If the file does not exist, it returns defaults without error.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	if path == "" {
		path = defaultConfigPath()
	}

	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}

	return cfg, nil
}

func defaultConfigPath() string {
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && sudoUser != "root" {
		if u, err := lookupUser(sudoUser); err == nil && u.HomeDir != "" {
			return filepath.Join(u.HomeDir, ".config", "squeaky", "squeaky.yaml")
		}
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(configDir, "squeaky", "squeaky.yaml")
}
