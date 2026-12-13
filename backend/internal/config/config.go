package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct{
	DBURL string
	JWTSecret string
}
func Load() (*Config, error) {
	err := godotenv.Load("../.env")
	if err != nil {
		return nil, err
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return nil , fmt.Errorf("database url is empty")
	}
	JWTSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if JWTSecret == "" {
		return nil, fmt.Errorf("JWT is empty")
	}
	return &Config{DBURL: databaseURL, JWTSecret: JWTSecret}, nil
}
