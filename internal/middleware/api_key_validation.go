package middleware

import "github.com/gin-gonic/gin"

func ApiKeyMiddleware(validKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-KEY")

		if apiKey == "" {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "API key is missing",
			})
			return
		}

		if apiKey != validKey {
			c.AbortWithStatusJSON(403, gin.H{
				"error": "API key invalid",
			})
			return
		}

		c.Next()
	}
}
