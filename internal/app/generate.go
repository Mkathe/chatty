package app

import (
	"chatty/internal/model"
	"chatty/internal/store"
	"chatty/pkg/auth"
	"chatty/pkg/config"
	"chatty/pkg/db/postgres"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/hashicorp/go-hclog"
)

func (s *server) generate() error {
	s.logger = hclog.New(&hclog.LoggerOptions{
		Name:       "chatty",
		JSONFormat: true,
	})
	s.app = fiber.New()
	println(config.Get().DBUser, config.Get().DBPassword, config.Get().DBHost, config.Get().DBPort, config.Get().DBName)
	db, err := postgres.LoadDatabase(fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		config.Get().DBUser,
		config.Get().DBPassword,
		config.Get().DBHost,
		config.Get().DBPort,
		config.Get().DBName,
	))
	if err != nil {
		return err
	}
	s.db = db
	s.upgrader = &websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		EnableCompression: false,
	}
	s.hubs = make(map[uuid.UUID]*model.Hub)

	s.storeHub = store.NewStoreHub(s.db, s.logger)
	s.storeUser = store.NewStoreUser(s.db, s.logger)
	s.storeMessage = store.NewStoreMessage(s.db, s.logger)

	err = s.initHubsFromDB()
	if err != nil {
		return err
	}

	auth.JwtSecret = []byte(config.Get().JwtKey)

	s.useMiddlewares()
	s.initRoutes()
	return nil
}
