package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
)
func AuthMiddleware(secret string) gin.HandlerFunc{

	return func(c *gin.Context){
		getToken := c.GetHeader("Authorization")
		if !strings.HasPrefix(getToken, "Bearer "){
			c.AbortWithStatusJSON(401, gin.H{
				"err": "invalid token",
			})
			return
		}
		token := strings.TrimPrefix(strings.TrimSpace(getToken), "Bearer ")
		if strings.TrimSpace(token) == ""{
			c.AbortWithStatusJSON(401, gin.H{
				"err": "Unauthorized",
			})
			return
		}

		parseToken, err := ParseToken(token, secret, "access")
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{
				"err": "Unauthorized",
			})
			return
		}
		c.Set("account_id", parseToken.AccountID)
		c.Set("role", parseToken.Role)
		c.Next()



	}
}
