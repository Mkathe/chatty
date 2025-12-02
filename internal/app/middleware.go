package app

import (
	"chatty/pkg/auth"

	"github.com/ansrivas/fiberprometheus/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func (s *server) useMiddlewares() {
	s.app.Use(cors.New(cors.Config{
		AllowMethods:     "GET, POST, PATCH, DELETE, OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
		AllowOrigins:     "http://localhost:63342, http://127.0.0.1:63342, http://localhost:5173",
	}))

	prometheus := fiberprometheus.New("chatty")
	prometheus.RegisterAt(s.app, "/metrics")
	s.app.Use(prometheus.Middleware)
	s.app.Use(auth.Auth)
}
