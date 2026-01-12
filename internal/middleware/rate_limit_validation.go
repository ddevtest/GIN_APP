package middleware

import (
	"net"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	visitors = make(map[string]*visitor)
	mu       sync.Mutex
)

func CleanUpVisitors() {
	for {
		time.Sleep(time.Minute)
		mu.Lock()

		for ip, v := range visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(visitors, ip)
			}
		}
		mu.Unlock()
	}
}

func getLimiter(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	if v, exists := visitors[ip]; exists {
		v.lastSeen = time.Now()
		return v.limiter
	}

	limiter := rate.NewLimiter(1, 1) //change to 5 , 10 (5 requests per second, burst up to 10)
	visitors[ip] = &visitor{
		limiter:  limiter,
		lastSeen: time.Now(),
	}
	return limiter

}

func RateLimitMiddleware() gin.HandlerFunc {
	go CleanUpVisitors()

	return func(c *gin.Context) {
		ip := net.ParseIP(c.ClientIP())
		if ip == nil {
			c.AbortWithStatusJSON(400, gin.H{
				"error": "invalid IP",
			})
			return
		}

		limiter := getLimiter(ip.String())
		if !limiter.Allow() {
			c.AbortWithStatusJSON(429, gin.H{
				"error": "too many request",
			})
			return
		}

		c.Next()

	}
}
