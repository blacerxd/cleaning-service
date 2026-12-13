package middlewares

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(accountID int32, role string, secret string) (string, error){
	tokenStruct := Claims{AccountID: accountID, Role: role}
	tokenStruct.ExpiresAt = jwt.NewNumericDate(time.Now().Add(15 * time.Minute))

	claimToken := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenStruct)


	signedToken, err := claimToken.SignedString([]byte(secret))
	if err != nil{
		return "", err
	}
	return signedToken, nil
}

func ParseToken(signedToken, secret string) (*Claims, error){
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
	return &tokenStruct, nil
}
