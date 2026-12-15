package middlewares

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(accountID int32, role string, secret string, tokenType string) (string, error){
	tokenStruct := Claims{AccountID: accountID, Role: role, TokenType: tokenType}
	switch  tokenType{
	case "access": tokenStruct.ExpiresAt = jwt.NewNumericDate(time.Now().Add(15 * time.Minute))
	case "refresh": tokenStruct.ExpiresAt = jwt.NewNumericDate(time.Now().Add(168 * time.Hour))
	default: return "", fmt.Errorf("Invalid token type")
	}
	claimToken := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenStruct)


	signedToken, err := claimToken.SignedString([]byte(secret))
	if err != nil{
		return "", err
	}
	return signedToken, nil
}

func ParseToken(signedToken, secret string, tokenType string) (*Claims, error){
	tokenStruct := Claims{}

	token, err := jwt.ParseWithClaims(signedToken, &tokenStruct, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg(){
			return nil, fmt.Errorf("invalid alg token")
		}
		return []byte(secret), nil})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")

	}
	if tokenStruct.TokenType != tokenType {
		return nil, fmt.Errorf("invalid token type")
	}
	return &tokenStruct, nil
}
