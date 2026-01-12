package middleware

import (
	// "bytes"
	// "io"
	// "log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BodyLimitMiddleware(maxBytes int64) gin.HandlerFunc {

	// this logic tell go when parsing request if exceed limit then return
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(
			c.Writer,
			c.Request.Body,
			maxBytes,
		)

		c.Next()
	}

	// this logic if you wanna force check the limit before it hits your controller
	// return func(c *gin.Context) {
	// 	body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxBytes+1))
	// 	if err != nil {
	// 		c.AbortWithStatus(400)
	// 		return
	// 	}

	// 	if int64(len(body)) > maxBytes {
	// 		log.Println("REQ BODY EXCEED LIMIT <<<<<<<<<<< ")
	// 		c.AbortWithStatus(413)
	// 		return
	// 	}

	// 	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	// 	c.Next()

	// }

}
