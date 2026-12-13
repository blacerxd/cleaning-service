package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword (password string) (string, error){


	hashPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil{
		return "", err
	}
	return string(hashPass), nil
}

func CheckPassword (hashPassword, password string) error{
	if err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password)); err!= nil{
		return fmt.Errorf("invalid password %w", err)
	}
	return nil
}
