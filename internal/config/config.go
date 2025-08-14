package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	Port        string
	Host        string
	StaticDir   string
	TemplateDir string
	FramesDir   string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		Host:        getEnv("HOST", "0.0.0.0"),
		StaticDir:   getEnv("STATIC_DIR", "static"),
		TemplateDir: getEnv("TEMPLATE_DIR", "templates"),
		FramesDir:   getEnv("FRAMES_DIR", "/Users/jiteshbhati/Projects/tf2_frames"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *Config) GetStaticDir() string {
	return filepath.Clean(c.StaticDir)
}

func (c *Config) GetTemplateDir() string {
	return filepath.Clean(c.TemplateDir)
}

func (c *Config) GetFramesDir() string {
	return filepath.Clean(c.FramesDir)
}
