package model

import "time"

var ValidTypes = map[string]bool{
	"user_action": true,
	"system":      true,
	"error":       true,
	"info":        true,
}

type Event struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Source    string    `json:"source"`
	Message   string    `json:"message"`
}

type CreateEventRequest struct {
	Type    string `json:"type"`
	Source  string `json:"source"`
	Message string `json:"message"`
}
