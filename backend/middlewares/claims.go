package middlewares

import "github.com/golang-jwt/jwt/v5"

type Claims struct{
	jwt.RegisteredClaims
	AccountID int32 `json:"account_id"`
	Role string	`json:"role"`
	TokenType string `json:"token_type"`
}
