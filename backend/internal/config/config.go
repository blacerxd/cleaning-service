package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func Load() (string, error) {
	err := godotenv.Load("../.env")
	if err != nil {
		return "", err
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL =="" {
		return "", fmt.Errorf("database url is empty")
	}
	return databaseURL, nil
}
