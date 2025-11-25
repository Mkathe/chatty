package app

import (
	"chatty/internal/model"
	"chatty/pkg/config"
	"database/sql"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/hashicorp/go-hclog"
)

type server struct {
	app          *fiber.App
	logger       hclog.Logger
	db           *sql.DB
	upgrader     *websocket.Upgrader
	hubs         map[uuid.UUID]*model.Hub
	storeHub     HubRepository
	storeUser    UserRepository
	storeMessage MessageRepository
}

func Run() error {
	var err error
	s := new(server)
	errChan := make(chan error)

	err = s.generate()
	if err != nil {
		return err
	}

	go func() {
		err = s.app.Listen(":" + config.Get().Port)
		if err != nil {
			errChan <- err
			s.logger.Error("Error starting server", "error", err)
		}
	}()

	select {
	case err = <-errChan:
		return err
	}
}
