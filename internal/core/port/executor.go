// Package port
package port

type Executor interface {
	Exec(cmd string) (string, error)
	StreamLogs(service string) (<-chan string, error)
	ListServices() ([]string, error)
}
