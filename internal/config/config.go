package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type Env struct {
	Name         string
	Key          string
	Value        string
	DefaultValue string
	IsRequired   bool
}

const DefaultRegistryURL = "https://registry.unicli.varun.win"

var Config = []Env{
	{
		Name:  "RegistryURL",
		Key:   "UNICLI_REGISTRY_URL",
		Value: DefaultRegistryURL,
	},
}

// HomeDir is the root for UniCLI's user data.
func HomeDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to find home directory: %w", err)
	}
	return filepath.Join(homeDir, ".unicli"), nil
}

// Load initializes and validates the application configuration.
func Load() ([]Env, error) {
	configPath, err := getDefaultConfigPath()
	if err != nil {
		return nil, err
	}

	config := append([]Env{}, Config...)

	config = append(config, Env{
		Name:       "ConfigPath",
		Key:        "UNICLI_CONFIG_PATH",
		Value:      configPath,
		IsRequired: true,
	})

	config = append(config, Env{
		Name:       "CachePath",
		Key:        "UNICLI_CACHE_PATH",
		Value:      getDefaultCachePath(),
		IsRequired: false,
	})

	config = append(config, Env{
		Name:       "InstallPath",
		Key:        "UNICLI_INSTALL_PATH",
		Value:      getDefaultInstallPath(),
		IsRequired: false,
	})

	config = append(config, Env{
		Name:       "LogLevel",
		Key:        "UNICLI_LOG_LEVEL",
		Value:      "info",
		IsRequired: false,
	})

	for i := range config {
		// Environment variable takes precedence over default value.
		if value, exists := os.LookupEnv(config[i].Key); exists {
			config[i].Value = value
		}

		// Use DefaultValue if Value is empty.
		if config[i].Value == "" {
			config[i].Value = config[i].DefaultValue
		}

		// Validate required configuration.
		if config[i].IsRequired && config[i].Value == "" {
			return nil, fmt.Errorf(
				"required configuration %q is not set",
				config[i].Key,
			)
		}
	}

	return config, nil
}

func getDefaultConfigPath() (string, error) {
	configDir, err := HomeDir()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(configDir, 0750); err != nil {
		return "", fmt.Errorf(
			"failed to create config directory %q: %w",
			configDir,
			err,
		)
	}

	configFile := filepath.Join(configDir, "uncli.conf")

	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		file, err := os.Create(configFile)
		if err != nil {
			return "", fmt.Errorf(
				"failed to create config file %q: %w",
				configFile,
				err,
			)
		}

		if err := file.Close(); err != nil {
			return "", fmt.Errorf(
				"failed to close config file %q: %w",
				configFile,
				err,
			)
		}
	} else if err != nil {
		return "", fmt.Errorf(
			"failed to check config file %q: %w",
			configFile,
			err,
		)
	}

	return configFile, nil
}

func getDefaultCachePath() string {
	baseDir, err := HomeDir()
	if err != nil {
		return ""
	}

	cacheDir := filepath.Join(baseDir, "cache")

	_ = os.MkdirAll(cacheDir, 0750)

	return cacheDir
}

func getDefaultInstallPath() string {
	baseDir, err := HomeDir()
	if err != nil {
		return ""
	}

	installDir := filepath.Join(baseDir, "registry")

	_ = os.MkdirAll(installDir, 0750)

	return installDir
}
