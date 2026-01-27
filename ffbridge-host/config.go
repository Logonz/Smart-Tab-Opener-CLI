package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// ParamRule defines matching rules for a single query parameter
type ParamRule struct {
	Const    *string  `json:"const,omitempty"`
	Pattern  *string  `json:"pattern,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Required *bool    `json:"required,omitempty"` // default true
}

// Rule defines a URL matching rule
type Rule struct {
	Name            string               `json:"name"`
	Description     string               `json:"description,omitempty"`
	URLPattern      string               `json:"urlPattern"`
	Params          map[string]ParamRule `json:"params,omitempty"`
	UnmatchedParams string               `json:"unmatchedParams,omitempty"` // "ignore", "exact", "reject"
	OnMatch         string               `json:"onMatch,omitempty"`         // "focus", "focus-update", "open"
}

// Defaults defines default values for rules
type Defaults struct {
	UnmatchedParams string `json:"unmatchedParams,omitempty"`
	OnMatch         string `json:"onMatch,omitempty"`
}

// Config represents the rules configuration file
type Config struct {
	Version  int       `json:"version"`
	Rules    []Rule    `json:"rules"`
	Defaults *Defaults `json:"defaults,omitempty"`
}

// ConfigManager handles loading and caching the config file
type ConfigManager struct {
	mu         sync.RWMutex
	config     *Config
	configPath string
	loaded     bool
}

var globalConfigManager = &ConfigManager{}

// GetDefaultConfigPath returns the platform-specific default config path
func GetDefaultConfigPath() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(os.Getenv("USERPROFILE"), ".smart-tab-opener", "rules.json")
	case "darwin":
		home := os.Getenv("HOME")
		return filepath.Join(home, ".config", "smart-tab-opener", "rules.json")
	default: // linux and others
		// Use XDG_CONFIG_HOME if set, otherwise ~/.config
		configHome := os.Getenv("XDG_CONFIG_HOME")
		if configHome == "" {
			home := os.Getenv("HOME")
			configHome = filepath.Join(home, ".config")
		}
		return filepath.Join(configHome, "smart-tab-opener", "rules.json")
	}
}

// LoadConfig loads the config from the specified path or default location
func (cm *ConfigManager) LoadConfig(customPath string) (*Config, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Determine config path
	configPath := customPath
	if configPath == "" {
		configPath = GetDefaultConfigPath()
	}

	// Check if already loaded from same path
	if cm.loaded && cm.configPath == configPath {
		return cm.config, nil
	}

	// Try to read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Config file doesn't exist - that's OK, return nil config
			cm.config = nil
			cm.configPath = configPath
			cm.loaded = true
			return nil, nil
		}
		return nil, err
	}

	// Parse JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Validate version
	if config.Version != 1 {
		return nil, errors.New("unsupported config version")
	}

	// Apply defaults to rules
	if config.Defaults != nil {
		for i := range config.Rules {
			if config.Rules[i].UnmatchedParams == "" {
				config.Rules[i].UnmatchedParams = config.Defaults.UnmatchedParams
			}
			if config.Rules[i].OnMatch == "" {
				config.Rules[i].OnMatch = config.Defaults.OnMatch
			}
		}
	}

	// Set fallback defaults
	for i := range config.Rules {
		if config.Rules[i].UnmatchedParams == "" {
			config.Rules[i].UnmatchedParams = "exact"
		}
		if config.Rules[i].OnMatch == "" {
			config.Rules[i].OnMatch = "focus"
		}
	}

	cm.config = &config
	cm.configPath = configPath
	cm.loaded = true

	return &config, nil
}

// GetRule looks up a rule by name
func (cm *ConfigManager) GetRule(name string) *Rule {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return nil
	}

	for _, rule := range cm.config.Rules {
		if rule.Name == name {
			return &rule
		}
	}
	return nil
}

// FindMatchingRule finds a rule that matches the given URL pattern
// This is used for --auto mode
func (cm *ConfigManager) FindMatchingRule(url string) *Rule {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return nil
	}

	// For now, we do simple prefix matching on the URL pattern
	// The extension will do the actual URLPattern matching
	// Here we just find a candidate rule
	for _, rule := range cm.config.Rules {
		// Simple check: does the URL start with the scheme+host from urlPattern?
		// This is a heuristic - full matching is done in the extension
		if matchURLPatternPrefix(url, rule.URLPattern) {
			return &rule
		}
	}
	return nil
}

// matchURLPatternPrefix does a simple prefix match to find candidate rules
func matchURLPatternPrefix(url, pattern string) bool {
	// Extract the base URL from the pattern (before any : or * placeholders)
	// This is a simple heuristic

	// Find the first placeholder
	for i, c := range pattern {
		if c == ':' || c == '*' {
			// Match up to this point
			return len(url) >= i && url[:i] == pattern[:i]
		}
	}

	// No placeholders - check if URL starts with pattern
	return len(url) >= len(pattern) && url[:len(pattern)] == pattern
}

// RuleToMatchOptions converts a Rule to the matchOptions format expected by the extension
func RuleToMatchOptions(rule *Rule) map[string]any {
	options := map[string]any{
		"urlPattern":      rule.URLPattern,
		"unmatchedParams": rule.UnmatchedParams,
		"onMatch":         rule.OnMatch,
	}

	if len(rule.Params) > 0 {
		params := make(map[string]any)
		for name, pr := range rule.Params {
			param := make(map[string]any)
			if pr.Const != nil {
				param["const"] = *pr.Const
			}
			if pr.Pattern != nil {
				param["pattern"] = *pr.Pattern
			}
			if len(pr.Enum) > 0 {
				param["enum"] = pr.Enum
			}
			if pr.Required != nil {
				param["required"] = *pr.Required
			}
			params[name] = param
		}
		options["params"] = params
	}

	return options
}
