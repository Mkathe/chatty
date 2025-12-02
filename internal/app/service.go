package app

import (
	"chatty/internal/model"
	"chatty/pkg/sanitize"
	"context"
	"net/http"

	"github.com/google/uuid"
)

func (s *server) RunWs(hub *model.Hub, userId uuid.UUID, w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error("Upgrade is not successful", "error", err)
		return
	}

	username := sanitize.CleanStrict(r.URL.Query().Get("username"))
	if username == "" {
		username = "Anonymous"
	}

	client := &model.Client{
		Hub:      hub,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Username: username,
		UserId:   userId}
	client.HandleMessage = func(client *model.Client, msg string) {
		cleanMsg := sanitize.CleanMessage(msg)
		err = s.storeMessage.SaveMessage(context.Background(), &model.Message{
			HubId:    hub.Id,
			Username: client.Username,
			Content:  cleanMsg,
			UserId:   userId,
		})
		if err != nil {
			s.logger.Error("Failed to save message", "error", err)
			return
		}

	}
	if s.storeMessage != nil {
		messages, err := s.storeMessage.GetLastMessage(context.Background(), hub.Id, 50)
		if err != nil {
			s.logger.Error("GetLastMessage is not successful", "error", err)
			return
		} else {
			for _, msg := range messages {
				client.Send <- []byte(sanitize.CleanStrict(msg.Username) + ": " + sanitize.CleanMessage(msg.Content))
			}
		}

	}

	go client.WritePump()
	go client.ReadPump()
	client.Hub.Register <- client
	s.logger.Info("Client registered", "username", client.Username, "hub", hub.Name)
}

func (s *server) initHubsFromDB() error {
	hubsFromDb, err := s.storeHub.GetHubs()
	if err != nil {
		s.logger.Error("Failed to get hubs from DB", "error", err)
		return err
	}

	for _, h := range hubsFromDb {
		hub := &model.Hub{
			Id:         h.Id,
			Name:       h.Name,
			IsPrivate:  h.IsPrivate,
			Password:   h.Password,
			Clients:    make(map[*model.Client]bool),
			Register:   make(chan *model.Client),
			Unregister: make(chan *model.Client),
			Broadcast:  make(chan []byte),
		}

		s.hubs[h.Id] = hub
		go hub.Run()
		s.logger.Info("Hub started", "info", hub.Name)
	}
	return nil
}
