package ws

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

type ClientSession struct {
	ID   string
	Conn *websocket.Conn
	Send chan Message
}

func NewClientSession(conn *websocket.Conn, id string) *ClientSession {
	return &ClientSession{
		ID:   id,
		Conn: conn,
		Send: make(chan Message, 256),
	}
}

func (c *ClientSession) ReadPump(router *EventRouter) {
	defer func() {
		router.Uregister <- c
		c.Conn.Close()
	}()

	for {
		var msg Message
		if err := c.Conn.ReadJSON(&msg); err != nil {
			log.Printf("[%s] read error: %v", c.ID, err)
			break
		}
		router.Handle(c, msg)
	}
}

func (c *ClientSession) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteJSON(msg); err != nil {
				log.Println("write error:", err)
				return
			}
		case <-ticker.C:
			// keepalive ping
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Println("ping error:", err)
				return
			}
		}
	}
}
