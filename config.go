package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Site struct {
	Domain string            `json:"domain"`
	Keys   map[string]string `json:"keys"`
}

type Config struct {
	ActiveSite string  `json:"active_site"`
	Sites      []*Site `json:"sites"`
}

func configPath(dataDir string) string { return filepath.Join(dataDir, "config.json") }

func loadConfig(dataDir string) (*Config, error) {
	cfg := &Config{Sites: []*Site{}}
	b, err := os.ReadFile(configPath(dataDir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return nil, err
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, cfg); err != nil {
			return nil, err
		}
	}
	if cfg.Sites == nil {
		cfg.Sites = []*Site{}
	}
	for _, s := range cfg.Sites {
		if s.Keys == nil {
			s.Keys = map[string]string{}
		}
		if s.Domain != "" {
			s.Domain = normalizeDomain(s.Domain)
		}
	}
	return cfg, nil
}

func (c *Config) save(dataDir string) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(dataDir), b, 0o600)
}

func (c *Config) find(domain string) *Site {
	domain = normalizeDomain(domain)
	for _, s := range c.Sites {
		if s.Domain == domain {
			return s
		}
	}
	return nil
}

func (c *Config) ensure(domain string) *Site {
	domain = normalizeDomain(domain)
	if s := c.find(domain); s != nil {
		return s
	}
	s := &Site{Domain: domain, Keys: map[string]string{}}
	c.Sites = append(c.Sites, s)
	if c.ActiveSite == "" {
		c.ActiveSite = domain
	}
	return s
}

func normalizeDomain(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	v = strings.TrimPrefix(v, "https://")
	v = strings.TrimPrefix(v, "http://")
	if i := strings.IndexAny(v, "/?#"); i >= 0 {
		v = v[:i]
	}
	v = strings.TrimPrefix(strings.ToLower(v), "www.")
	return strings.TrimSpace(v)
}
