package config

import (
	"os"
	"strconv"
	"time"
)

// structures
type DBConfig struct {
	Host     string
	DB_Port  string
	User     string
	Password string
	DBName   string
}
type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}
type ServerConfig struct {
	Port string
}
type Config struct {
	DB     DBConfig
	JWT    JWTConfig
	Server ServerConfig
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func Load() *Config {
	hours, _ := strconv.Atoi(getEnv("Expiration", "24"))

	return &Config{
		DB: DBConfig{
			Host:     getEnv("Host", "localhost"),
			DB_Port:  getEnv("Port", "3306"),
			User:     getEnv("User", "root"),
			Password: getEnv("Password", ""),
			DBName:   getEnv("DBName", "task2"),
		},
		JWT: JWTConfig{
			Secret:     getEnv("Secret", ""),
			Expiration: time.Duration(hours) * time.Hour,
		},
		Server: ServerConfig{
			Port: getEnv("Port", "8000"),
		},
	}
}
