package config

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the application
// (структура соответствует secrets.yml)
type Config struct {
	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"database"`
	Server struct {
		Port int `yaml:"port"`
	} `yaml:"server"`
	JWT struct {
		Secret string `yaml:"secret"`
	} `yaml:"jwt"`
}

// LoadConfig loads configuration from secrets.yml
func LoadConfig() (*Config, error) {
	file, err := os.Open("secrets.yml")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// GetDatabaseURL returns the database connection string
func (c *Config) GetDatabaseURL() string {
	return "host=" + c.Database.Host +
		" port=" + itoa(c.Database.Port) +
		" user=" + c.Database.User +
		" password=" + c.Database.Password +
		" dbname=" + c.Database.Name +
		" sslmode=" + c.Database.SSLMode
}

// GetServerPort returns the server port as string
func (c *Config) GetServerPort() string {
	return itoa(c.Server.Port)
}

// GetJWTSecret returns the JWT secret
func (c *Config) GetJWTSecret() string {
	return c.JWT.Secret
}

// itoa is a helper to convert int to string
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
