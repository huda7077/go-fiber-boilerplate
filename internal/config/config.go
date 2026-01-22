package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort string
	DB      DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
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
	viper.SetDefault("APP_PORT", "8080")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_TIMEZONE", "Asia/Jakarta")

	if err := viper.ReadInConfig(); err != nil {
		log.Println("⚠️  Config file not found, using ENV only")
	}

	Cfg = &Config{
		AppPort: viper.GetString("APP_PORT"),
		DB: DatabaseConfig{
			Host:     viper.GetString("DB_HOST"),
			Port:     viper.GetString("DB_PORT"),
			User:     viper.GetString("DB_USER"),
			Password: viper.GetString("DB_PASSWORD"),
			Name:     viper.GetString("DB_NAME"),
			SSLMode:  viper.GetString("DB_SSLMODE"),
			TimeZone: viper.GetString("DB_TIMEZONE"),
		},
	}

	validate()
}

func validate() {
	required := map[string]string{
		"DB_HOST":     viper.GetString("DB_HOST"),
		"DB_PORT":     viper.GetString("DB_PORT"),
		"DB_USER":     viper.GetString("DB_USER"),
		"DB_PASSWORD": viper.GetString("DB_PASSWORD"),
		"DB_NAME":     viper.GetString("DB_NAME"),
	}

	for key, val := range required {
		if val == "" {
			log.Fatalf("❌ ENV %s is required", key)
		}
	}
}
