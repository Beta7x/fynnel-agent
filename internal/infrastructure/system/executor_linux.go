// Package system
package system

import (
	"bufio"
	"bytes"
	"os/exec"
)

type platformExecutor struct{}

// Ensure type implements core port.Executor by simple adapter in this package scope

func NewExecutor() *platformExecutor { return &platformExecutor{} }

func (p *platformExecutor) Exec(cmdStr string) (string, error) {
	cmd := exec.Command("bash", "-c", cmdStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (p *platformExecutor) StreamLogs(service string) (<-chan string, error) {
	out := make(chan string)
	cmd := exec.Command("journalctl", "-u", service, "-f")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			out <- scanner.Text()
		}
		close(out)
		cmd.Wait()
	}()

	return out, nil
}

func (p *platformExecutor) ListServices() ([]string, error) {
	cmd := exec.Command("systemctl", "list-units", "--type=service", "--no-pager", "--no-legend")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(out, []byte("\n"))

	var res []string
	for _, l := range lines {
		if len(l) > 0 {
			res = append(res, string(l))
		}
	}

	return res, nil
}
