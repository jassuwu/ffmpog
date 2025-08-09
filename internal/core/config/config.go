package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/jassuwu/ffmpog/pkg/shared"
)

// Manager handles configuration loading and saving
type Manager struct {
	configPath string
}

// NewManager creates a new config manager
func NewManager(configPath string) *Manager {
	if configPath == "" {
		configPath = shared.GetConfigPath()
	}

	return &Manager{
		configPath: configPath,
	}
}

// Load loads configuration from file, falling back to defaults
func (m *Manager) Load() (*shared.Config, error) {
	// Start with defaults
	config := shared.DefaultConfig

	// Check if config file exists
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		// Config file doesn't exist, ensure directory exists and create default
		if err := m.ensureConfigDir(); err != nil {
			return &config, err
		}

		// Save default config
		if err := m.Save(&config); err != nil {
			// Don't fail if we can't save, just return defaults
			return &config, nil
		}

		return &config, nil
	}

	// Load from file
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return &config, shared.WrapError(err, "failed to read config file")
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return &config, shared.WrapError(err, "failed to parse config file")
	}

	// Validate and apply defaults for missing fields
	m.applyDefaults(&config)

	return &config, nil
}

// Save saves configuration to file
func (m *Manager) Save(config *shared.Config) error {
	if err := m.ensureConfigDir(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return shared.WrapError(err, "failed to marshal config")
	}

	if err := os.WriteFile(m.configPath, data, 0644); err != nil {
		return shared.WrapError(err, "failed to write config file")
	}

	return nil
}

// Update updates specific configuration values
func (m *Manager) Update(updates map[string]interface{}) error {
	config, err := m.Load()
	if err != nil {
		return err
	}

	// Apply updates
	for key, value := range updates {
		if err := m.updateField(config, key, value); err != nil {
			return err
		}
	}

	return m.Save(config)
}

// ensureConfigDir ensures the configuration directory exists
func (m *Manager) ensureConfigDir() error {
	dir := filepath.Dir(m.configPath)
	return os.MkdirAll(dir, 0755)
}

// applyDefaults ensures all required fields have values
func (m *Manager) applyDefaults(config *shared.Config) {
	defaults := shared.DefaultConfig

	if config.Temperature == 0 {
		config.Temperature = defaults.Temperature
	}
	if config.Custom == nil {
		config.Custom = make(map[string]string)
	}
}

// updateField updates a specific configuration field
func (m *Manager) updateField(config *shared.Config, key string, value interface{}) error {
	switch key {
	case "api_key":
		if v, ok := value.(string); ok {
			config.APIKey = v
		}
	case "temperature":
		if v, ok := value.(float32); ok {
			config.Temperature = v
		} else if v, ok := value.(float64); ok {
			config.Temperature = float32(v)
		}
	default:
		// Handle custom fields
		if v, ok := value.(string); ok {
			if config.Custom == nil {
				config.Custom = make(map[string]string)
			}
			config.Custom[key] = v
		}
	}

	return nil
}

// GetConfigPath returns the configuration file path
func (m *Manager) GetConfigPath() string {
	return m.configPath
}

// Validate validates the configuration
func (m *Manager) Validate(config *shared.Config) []error {
	var errors []error

	// Force model to default; ignore custom values (not stored in config anymore)

	// Validate temperature
	if config.Temperature < 0 || config.Temperature > 2 {
		errors = append(errors, &shared.ConfigError{
			Field:   "temperature",
			Value:   string(rune(config.Temperature)),
			Message: "temperature must be between 0 and 2",
		})
	}

	return errors
}

// Reset resets configuration to defaults
func (m *Manager) Reset() error {
	config := shared.DefaultConfig
	return m.Save(&config)
}

// Backup creates a backup of the current configuration
func (m *Manager) Backup() error {
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		return nil // No config to backup
	}

	backupPath := m.configPath + ".backup"

	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return shared.WrapError(err, "failed to read config for backup")
	}

	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return shared.WrapError(err, "failed to write backup")
	}

	return nil
}

// LoadFromBackup restores configuration from backup
func (m *Manager) LoadFromBackup() error {
	backupPath := m.configPath + ".backup"

	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return shared.WrapError(err, "no backup file found")
	}

	data, err := os.ReadFile(backupPath)
	if err != nil {
		return shared.WrapError(err, "failed to read backup file")
	}

	if err := os.WriteFile(m.configPath, data, 0644); err != nil {
		return shared.WrapError(err, "failed to restore from backup")
	}

	return nil
}
