package main

import (
	"log"
	"net/http"

	"github.com/Beta7x/fynnel-agent/internal/handler"
	"github.com/Beta7x/fynnel-agent/internal/ws"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	router := ws.NewEventRouter()
	handler.RegisterHandlers(router) // 🔥 daftar event handler

	go router.Run()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("upgrade error:", err)
			return
		}
		client := ws.NewClientSession(conn, uuid.NewString())
		router.Register <- client

		go client.ReadPump(router)
		go client.WritePump()
	})

	log.Println("🚀 Stream Daemon running on :8000")
	http.ListenAndServe(":8000", nil)
}
