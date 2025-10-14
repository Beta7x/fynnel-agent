// Package router
package router

import (
	"log"
	"net/http"

	"github.com/Beta7x/fynnel-agent/internal/core/port"
	wsHandler "github.com/Beta7x/fynnel-agent/internal/delivery/websocket"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

// New returns an http.Handler which upgrades incoming connections to websocket and delegates to handler
func New(exec port.Executor) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("upgrade error: %v", err)
			return
		}

		h := wsHandler.NewHandler(conn, exec)
		go h.Serve() // each connection handle in own goroutine
	})

	return mux
}
