package configs

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Env     string
	AppPort int
	DB      DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
	TimeZone string
}

var Cfg *Config

func Load() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	// Default values
	viper.SetDefault("APP_ENV", "production")
	viper.SetDefault("APP_PORT", "8080")

	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_TIMEZONE", "Asia/Jakarta")

	if err := viper.ReadInConfig(); err != nil {
		log.Println("⚠️  .env file not found → using environment variables and defaults only")
	}

	cfg := Config{
		Env:     viper.GetString("APP_ENV"),
		AppPort: viper.GetInt("APP_PORT"),
		DB: DatabaseConfig{
			Host:     viper.GetString("DB_HOST"),
			Port:     viper.GetInt("DB_PORT"),
			User:     viper.GetString("DB_USER"),
			Password: viper.GetString("DB_PASSWORD"),
			Name:     viper.GetString("DB_NAME"),
			SSLMode:  viper.GetString("DB_SSLMODE"),
			TimeZone: viper.GetString("DB_TIMEZONE"),
		},
	}

	cfg.Env = strings.ToLower(strings.TrimSpace(cfg.Env))

	Cfg = &cfg

	validate()
}

func (c *Config) IsDevelopment() bool {
	switch c.Env {
	case "development":
		return true
	default:
		return false
	}
}

func (c *Config) IsProduction() bool {
	return !c.IsDevelopment()
}

func validate() {
	// Validate App
	if Cfg.AppPort < 1 || Cfg.AppPort > 65535 {
		log.Fatalf("❌ Invalid APP_PORT: %d (only 1–65535 are allowed)", Cfg.AppPort)
	}
	if Cfg.Env != "production" && Cfg.Env != "development" {
		log.Fatalf("❌ Invalid APP_ENV: %s (only production and development are allowed)", Cfg.Env)
	}

	// Validate DB
	if Cfg.DB.Host == "" {
		log.Fatal("❌ DB_HOST is required")
	}
	if Cfg.DB.Port < 1 || Cfg.DB.Port > 65535 {
		log.Fatalf("❌ Invalid DB_PORT: %d (only 1–65535 are allowed)", Cfg.DB.Port)
	}
	if Cfg.DB.User == "" {
		log.Fatal("❌ DB_USER is required")
	}
	if Cfg.DB.Password == "" {
		log.Fatal("❌ DB_PASSWORD is required")
	}
	if Cfg.DB.Name == "" {
		log.Fatal("❌ DB_NAME is required")
	}
}
