// Package usecase
package usecase

import (
	"log"

	"github.com/Beta7x/fynnel-agent/internal/core/entity"
	"github.com/Beta7x/fynnel-agent/internal/core/port"
)

// StreamUsecase contains business logic and depends on port.Executor
type StreamUsecase struct {
	Exec port.Executor
}

func NewStreamUsecase(e port.Executor) *StreamUsecase {
	return &StreamUsecase{Exec: e}
}

// TODO: should be separates in other files

func (u *StreamUsecase) HandleExec(command string) entity.Result {
	out, err := u.Exec.Exec(command)
	if err != nil {
		log.Printf("exec error: %v", err)
		return entity.Result{Output: out, Error: err.Error()}
	}
	return entity.Result{Output: out}
}

func (u *StreamUsecase) HandleStreamLogs(service string) (<-chan string, error) {
	return u.Exec.StreamLogs(service)
}

func (u *StreamUsecase) HandleListServices() ([]string, error) {
	return u.Exec.ListServices()
}
