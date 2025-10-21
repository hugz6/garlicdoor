// Package config handles GarlicDoor's configuration
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config struct defines the root of yaml config.
type Config struct {
	Title       string    `yaml:"title"`
	Description string    `yaml:"description"`
	Logo        string    `yaml:"logo"`
	Sections    []Section `yaml:"sections"`
}

// Section handles the different sections of the portal.
type Section struct {
	Title   string `yaml:"title"`
	Type    string `yaml:"type"`
	Content string `yaml:"content,omitempty"`
	Items   []Link `yaml:"items,omitempty"`
}

// Link handles links on the portal.
type Link struct {
	Name        string `yaml:"name"`
	URL         string `yaml:"url"`
	Description string `yaml:"description,omitempty"`
}

// NewConfig create a new config.
func NewConfig(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
