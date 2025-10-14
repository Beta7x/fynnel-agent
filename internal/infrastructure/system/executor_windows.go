// Package system
package system

import (
	"bufio"
	"bytes"
	"os/exec"
)

type platformExecutor struct{}

func NewExecutor() *platformExecutor { return &platformExecutor{} }

func (p *platformExecutor) Exec(cmdStr string) (string, error) {
	cmd := exec.Command("powershell", "-Command", cmdStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func (p *platformExecutor) StreamLogs(service string) (<-chan string, error) {
	out := make(chan string)
	cmd := exec.Command("powershell", "-Command", `Get-WinEvent -LogName Application -MaxEvents 0 -Wait`)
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
	cmd := exec.Command("powershell", "-Command", `Get-Service | Select-Obeject -ExpandProperty Name`)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := bytes.Split(out, []byte("\r\n"))
	var res []string
	for _, l := range lines {
		if len(l) > 0 {
			res = append(res, string(l))
		}
	}

	return res, nil
}
