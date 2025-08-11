package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Youtube struct {
		ApiKey    string `yaml:"api_key"`
		ChannelId string `yaml:"channel_id"`
	} `yaml:"youtube"`
	Bluesky struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"bluesky"`
	Hugo struct {
		BaseUrl string `yaml:"base_url"`
	} `yaml:"hugo"`
}

func LoadConfig() (Config, error) {
	cfg := Config{}

	// Load YAML configuration
	yamlFile, err := os.ReadFile("config/config.yaml")
	if err != nil {
		return cfg, fmt.Errorf("failed to read config.yaml: %w", err)
	}
	err = yaml.Unmarshal(yamlFile, &cfg)
	if err != nil {
		return cfg, fmt.Errorf("failed to unmarshal config.yaml: %w", err)
	}

	// Load environment variables
	err = godotenv.Load()
	if err != nil {
		fmt.Println("No .env file found") // Not a fatal error
	}

	// Override with environment variables
	if apiKey := os.Getenv("YOUTUBE_API_KEY"); apiKey != "" {
		cfg.Youtube.ApiKey = apiKey
	}
        if channelId := os.Getenv("YOUTUBE_CHANNEL_ID"); channelId != "" {
		cfg.Youtube.ChannelId = channelId
	}
	// ... other environment variables

	return cfg, nil
}

func main() {
	config, err := LoadConfig()
	if err != nil {
		fmt.Println("Error loading configuration:", err)
		return
	}

	fmt.Printf("Loaded configuration: %+v\n", config)
}