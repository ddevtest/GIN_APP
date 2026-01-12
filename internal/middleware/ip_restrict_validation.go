package middleware

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

type IPRestrict struct {
	allowed []*net.IPNet
}

func NewIPRestrict(allowList []string) (*IPRestrict, error) {
	var nets []*net.IPNet

	for _, ip := range allowList {
		if !containsCIDR(ip) {
			ip += "/32"
		}

		_, ipNet, err := net.ParseCIDR(ip)
		if err != nil {
			return nil, err
		}
		nets = append(nets, ipNet)
	}
	return &IPRestrict{allowed: nets}, nil
}

func containsCIDR(s string) bool {
	return net.ParseIP(s) == nil
}

func (r *IPRestrict) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := net.ParseIP(c.ClientIP())
		if clientIP == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "invalid client ip",
			})
			return
		}

		for _, net := range r.allowed {
			if net.Contains(clientIP) {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "ip not allowed",
		})
	}
}
