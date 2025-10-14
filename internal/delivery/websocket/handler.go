// Package websocket
package websocket

import (
	"encoding/json"
	"log"

	"github.com/Beta7x/fynnel-agent/internal/core/entity"
	"github.com/Beta7x/fynnel-agent/internal/core/port"
	"github.com/Beta7x/fynnel-agent/internal/infrastructure/runtimeinfo"
	"github.com/gorilla/websocket"
)

type Handler struct {
	conn *websocket.Conn
	exec port.Executor
}

func NewHandler(conn *websocket.Conn, exec port.Executor) *Handler {
	return &Handler{
		conn: conn,
		exec: exec,
	}
}

// message models
type wsReq struct {
	Action string          `json:"action"`
	Data   json.RawMessage `json:"data,omitempty"`
}

type execReq struct {
	Command string `json:"command"`
}

type streamReq struct {
	Service string `json:"service"`
}

// Serve handles lifecycle of the websocket connection
func (h *Handler) Serve() {
	// send agent metadata on connect
	info := runtimeinfo.Get()
	_ = h.conn.WriteJSON(map[string]any{"event": "agent_info", "data": info})

	for {
		var req wsReq
		if err := h.conn.ReadJSON(&req); err != nil {
			log.Printf("read json error: %v", err)
			return
		}

		switch req.Action {
		case "exec":
			var er execReq
			_ = json.Unmarshal(req.Data, &er)
			res, _ := h.exec.Exec(er.Command)
			_ = h.conn.WriteJSON(entity.Result{Output: res})

		case "stream_logs":
			var sr streamReq
			_ = json.Unmarshal(req.Data, &sr)
			ch, err := h.exec.StreamLogs(sr.Service)
			if err != nil {
				_ = h.conn.WriteJSON(map[string]any{"event": "error", "data": err.Error()})
				continue
			}

			// stream lines back to client
			go func(c <-chan string) {
				for line := range c {
					_ = h.conn.WriteJSON(map[string]any{"event": "log", "data": line})
				}
				_ = h.conn.WriteJSON(map[string]any{"event": "stream_done"})
			}(ch)

		case "list_services":
			list, err := h.exec.ListServices()
			_ = h.conn.WriteJSON(map[string]any{"event": "services_list", "data": list, "error": err})

		default:
			h.conn.WriteJSON(map[string]any{"event": "error", "data": "unknown action"})
		}
	}
}
