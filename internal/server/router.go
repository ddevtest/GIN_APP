package server

import (
	"gin-app/internal/db"
	"gin-app/internal/handler"
	"gin-app/internal/middleware"
	"gin-app/internal/repository"
	"log/slog"

	"github.com/gin-gonic/gin"
)

func NewRouter(log *slog.Logger) *gin.Engine {
	r := gin.New()
	validApiKey := "x@#D13s" // change it to env var (windows/linux) to more secure
	maxBytes := 8 << 20      // 8MB // maximal request body (Body limit)
	allowedIP := []string{   // cannot rely on this because attacker can spoof the X-Forwaded-For, and pass this validation
		"127.0.0.1",
		"192.168.1.0/24",
		"10.115.201.178",
	}
	allowedProxies := []string{ // rely on this for maximum ip restrict protection
		"127.0.0.1",
		"::1/128", //localhost, you can add or change to your ALB or NGINX proxies IP
	}

	if err := r.SetTrustedProxies(allowedProxies); err != nil {
		panic(err)
	}
	ipRestrict, err := middleware.NewIPRestrict(allowedIP)
	if err != nil {
		panic(err)
	}
	// r := gin.Default()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(log))
	r.Use(ipRestrict.Middleware())

	userRepo := repository.NewUserRepository(db.Pool)
	userHandler := handler.NewUserHandler(userRepo)

	ginApp := r.Group("/ginapp")
	ginApp.Use(middleware.RateLimitMiddleware())
	ginApp.Use(middleware.BodyLimitMiddleware(int64(maxBytes)))
	{
		ginApp.GET("/ping", userHandler.Ping)
		ginApp.POST("/login", userHandler.Login)

		api := ginApp.Group("/api")
		api.Use(middleware.ApiKeyMiddleware(validApiKey))
		api.Use(middleware.JWTMiddleware())
		{
			api.GET("/users", userHandler.GetUsers)
			api.POST("/users", userHandler.CreateUser)
		}
	}

	return r
}
