package main

import (
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/smeets/alertbot/channels"
	"github.com/smeets/alertbot/triggers"
)

type Config struct {
	Channels ChannelsConfig  `toml:"channels"`
	Triggers []TriggerConfig `toml:"triggers"`
}

type ChannelsConfig struct {
	Stdout *StdoutConfig `toml:"stdout"`
	SMTP   *SMTPConfig   `toml:"smtp"`
}

type StdoutConfig struct {
	Enabled bool `toml:"enabled"`
}

type SMTPConfig struct {
	Host     string   `toml:"host"`
	Port     int      `toml:"port"`
	Username string   `toml:"username"`
	Password string   `toml:"password"`
	From     string   `toml:"from"`
	To       []string `toml:"to"`
}

type S3Config struct {
	AccessKey string `toml:"access_key"`
	SecretKey string `toml:"secret_key"`
	Endpoint  string `toml:"endpoint"`
}

type TriggerConfig struct {
	Name     string `toml:"name"`
	Type     string `toml:"type"`
	Schedule string `toml:"schedule"`
	// http fields
	URL          string `toml:"url"`
	Method       string `toml:"method"`
	ExpectStatus int    `toml:"expect_status"`
	TimeoutStr   string `toml:"timeout"`
	// file fields
	Path      string    `toml:"path"`
	MaxAgeStr string    `toml:"max_age"`
	S3        *S3Config `toml:"s3"`
}

// loadConfig reads and validates a TOML config from path.
func loadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()

	var cfg Config
	if _, err := toml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func validateConfig(cfg *Config) error {
	if cfg.Channels.Stdout == nil && cfg.Channels.SMTP == nil {
		return fmt.Errorf("config: at least one channel must be configured")
	}
	if cfg.Channels.SMTP != nil {
		s := cfg.Channels.SMTP
		if s.Host == "" {
			return fmt.Errorf("config: channels.smtp.host is required")
		}
		if s.Port == 0 {
			return fmt.Errorf("config: channels.smtp.port is required")
		}
		if s.From == "" {
			return fmt.Errorf("config: channels.smtp.from is required")
		}
		if len(s.To) == 0 {
			return fmt.Errorf("config: channels.smtp.to must have at least one recipient")
		}
	}

	names := make(map[string]bool, len(cfg.Triggers))
	for _, t := range cfg.Triggers {
		if t.Name == "" {
			return fmt.Errorf("config: every trigger must have a name")
		}
		if names[t.Name] {
			return fmt.Errorf("config: duplicate trigger name %q", t.Name)
		}
		if t.Type != "http" && t.Type != "file" {
			return fmt.Errorf("config: trigger %q has unknown type %q (must be http or file)", t.Name, t.Type)
		}
		if t.Schedule == "" {
			return fmt.Errorf("config: trigger %q requires a schedule", t.Name)
		}
		names[t.Name] = true
	}
	return nil
}

// buildChannels constructs the active Channel list from config.
func buildChannels(cfg *Config) []channels.Channel {
	var out []channels.Channel
	if cfg.Channels.Stdout != nil && cfg.Channels.Stdout.Enabled {
		out = append(out, channels.NewStdout())
	}
	if s := cfg.Channels.SMTP; s != nil {
		out = append(out, &channels.SMTP{
			Host:     s.Host,
			Port:     s.Port,
			Username: s.Username,
			Password: s.Password,
			From:     s.From,
			To:       s.To,
		})
	}
	return out
}

// buildRules constructs a named Rule for every configured trigger.
func buildRules(cfg *Config) (map[string]triggers.Rule, error) {
	rules := make(map[string]triggers.Rule, len(cfg.Triggers))

	for _, tc := range cfg.Triggers {
		switch tc.Type {
		case "http":
			var timeout time.Duration
			if tc.TimeoutStr != "" {
				var err error
				timeout, err = time.ParseDuration(tc.TimeoutStr)
				if err != nil {
					return nil, fmt.Errorf("trigger %q: invalid timeout %q: %w", tc.Name, tc.TimeoutStr, err)
				}
			}
			r, err := triggers.NewHTTP(tc.URL, tc.Method, tc.ExpectStatus, timeout, tc.Schedule)
			if err != nil {
				return nil, fmt.Errorf("trigger %q: %w", tc.Name, err)
			}
			rules[tc.Name] = r

		case "file":
			if tc.Path == "" {
				return nil, fmt.Errorf("trigger %q: file requires path", tc.Name)
			}
			if tc.MaxAgeStr == "" {
				return nil, fmt.Errorf("trigger %q: file requires max_age", tc.Name)
			}
			maxAge, err := time.ParseDuration(tc.MaxAgeStr)
			if err != nil {
				return nil, fmt.Errorf("trigger %q: invalid max_age %q: %w", tc.Name, tc.MaxAgeStr, err)
			}
			var s3opts triggers.S3Options
			if tc.S3 != nil {
				s3opts = triggers.S3Options{
					AccessKey: tc.S3.AccessKey,
					SecretKey: tc.S3.SecretKey,
					Endpoint:  tc.S3.Endpoint,
				}
			}
			r, err := triggers.NewFile(tc.Path, maxAge, s3opts, tc.Schedule)
			if err != nil {
				return nil, fmt.Errorf("trigger %q: %w", tc.Name, err)
			}
			rules[tc.Name] = r
		}
	}
	return rules, nil
}
