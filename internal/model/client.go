package model

import (
	"bytes"
	"chatty/pkg/sanitize"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	msgMaxLimit = 512
	pongWait    = 60 * time.Second
	pingPeriod  = (pongWait * 9) / 10
	writeTime   = 10 * time.Second
)

var newLine = []byte{'\n'}

type Client struct {
	Hub           *Hub
	Conn          *websocket.Conn
	Send          chan []byte
	Username      string
	UserId        uuid.UUID
	HandleMessage func(client *Client, msg string)
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(msgMaxLimit)
	err := c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	if err != nil {
		log.Println("Error setting read deadline:", err)
		return
	}
	c.Conn.SetPongHandler(func(string) error { c.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway) {
				log.Println("Error:", err)
			}
			break
		}

		msg := bytes.TrimSpace(bytes.Replace(message, []byte("\n"), []byte(" "), -1))
		cleanMsg := sanitize.CleanMessage(string(msg))
		fullMsg := []byte(c.Username + ": " + cleanMsg)
		c.Hub.Broadcast <- fullMsg

		if c.HandleMessage != nil {
			go c.HandleMessage(c, cleanMsg)
		}
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeTime))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			writer, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				log.Println("Error getting next writer:", err)
				return
			}
			writer.Write(message)
			n := len(c.Send)
			for i := 0; i < n; i++ {
				writer.Write(newLine)
				writer.Write(<-c.Send)
			}

			err = writer.Close()
			if err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeTime))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}

}
