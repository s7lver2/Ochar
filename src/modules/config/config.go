package config

import (
    "fmt"
    "path/filepath"

    "github.com/spf13/viper"
)

const (
	ConfigFileName = "config.json"
	DefaultModel   = "llama3.1:latest"   // cámbialo al modelo que prefieras por defecto
)

// SetupViper configura y lee la configuración
func SetupViper(baseDir string) error {
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath(baseDir)

	viper.SetDefault("name", "mi-personaje")
	viper.SetDefault("author", "Anónimo")
	viper.SetDefault("version", "0.1.0")
	viper.SetDefault("model", DefaultModel)

	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("error al leer configuración: %w", err)
		}
		// archivo no existe → es aceptable (init lo creará)
	}

	return nil
}

// SaveConfig guarda la configuración actual
func SaveConfig(baseDir string) error {
	path := filepath.Join(baseDir, ConfigFileName)
	return viper.WriteConfigAs(path)
}

// GetModel, GetProjectName, etc. (accesores simples)
func GetModel() string       { return viper.GetString("model") }
func GetProjectName() string { return viper.GetString("name") }