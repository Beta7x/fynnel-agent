// Package handler
package handler

import (
	"github.com/Beta7x/fynnel-agent/internal/service"
	"github.com/Beta7x/fynnel-agent/internal/ws"
)

func RegisterHandlers(r *ws.EventRouter) {
	r.RegisterHandler("exec_command", func(c *ws.ClientSession, msg ws.Message) {
		output := service.ExecCommand(msg)
		c.Send <- ws.Message{Type: "command_result", Data: output}
	})

	r.RegisterHandler("stream_logs", func(c *ws.ClientSession, msg ws.Message) {
		for logLine := range service.StreamLogs(msg) {
			c.Send <- ws.Message{Type: "log", Data: logLine}
		}
		c.Send <- ws.Message{Type: "done"}
	})
}
