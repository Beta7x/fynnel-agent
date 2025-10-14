// Package entity
package entity

// Command represents an action requested by client
type Command struct {
	Action string `json:"action"`
	Args   string `json:"args,omitempty"`
}

// Result represents command result
type Result struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}
