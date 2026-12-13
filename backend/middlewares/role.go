package middlewares

import "github.com/gin-gonic/gin"

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context){
		roleReq, ok := c.Get("role")
		if !ok {
			c.AbortWithStatusJSON(401, gin.H{
				"err": "Unauthorized",
			})
			return
		}
		roleStr, ok := roleReq.(string)
		if !ok {
			c.AbortWithStatusJSON(500, gin.H{
				"err": "INternal server error",
			})
			return
		}
		currentLevel := roleLevel(roleStr)
		if currentLevel == 0{
			c.AbortWithStatusJSON(403, gin.H{
				"err": "forbidden",
			})
			return
		}
		for _, value := range roles{
			requiredRole := roleLevel(value)
			if requiredRole == 0 {
				c.AbortWithStatusJSON(403, gin.H{
					"err": "forbidden",
				})
				return
			}
			if currentLevel >= requiredRole{
				c.Next()
				return
			}


		}
		c.AbortWithStatusJSON(403, gin.H{
			"err": "Forbidden",
		})


	}
}

func roleLevel(role string) int{
	switch role{
	case "user": return 1

	case "executor": return 2

	case "admin": return 3

	default: return 0
	}
}
