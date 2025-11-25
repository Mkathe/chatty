package model

import (
	"github.com/google/uuid"
)

type Hub struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	IsPrivate bool      `json:"is_private"`
	Password  string    `json:"-"`

	Clients    map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan []byte
}

type HubResponse struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	IsPrivate bool      `json:"is_private"`
}

func HubToResponse(h *Hub) HubResponse {
	return HubResponse{
		Id:        h.Id,
		Name:      h.Name,
		IsPrivate: h.IsPrivate,
	}
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true
			joinMsg := []byte(client.Username + " has joined to the chat")
			for c := range h.Clients {
				c.Send <- joinMsg
			}
		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)

				leaveMsg := []byte(client.Username + " has left to the chat")
				for c := range h.Clients {
					c.Send <- leaveMsg
				}
			}
		case message := <-h.Broadcast:
			for client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.Clients, client)
				}
			}

		}
	}
}
