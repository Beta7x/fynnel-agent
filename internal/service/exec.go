package service

import (
	"bytes"
	"os/exec"

	"github.com/Beta7x/fynnel-agent/internal/ws"
)

func ExecCommand(msg ws.Message) string {
	data := msg.Data.(map[string]any)
	cmdStr := data["cmd"].(string)

	cmd := exec.Command("bash", "-c", cmdStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.Run()

	return out.String()
}
