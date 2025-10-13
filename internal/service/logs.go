package service

import (
	"bufio"
	"os/exec"

	"github.com/Beta7x/fynnel-agent/internal/ws"
)

func StreamLogs(msg ws.Message) <-chan string {
	out := make(chan string)
	data := msg.Data.(map[string]any)
	target := data["target"].(string)

	go func() {
		defer close(out)

		cmd := exec.Command("journalctl", "-u", target, "-f")
		stdout, _ := cmd.StdoutPipe()
		cmd.Start()

		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			out <- scanner.Text()
		}
		cmd.Wait()
	}()

	return out
}
