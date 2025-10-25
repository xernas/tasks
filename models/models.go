package models

import (
	"time"
)

type Mapa map[string]ToDo

type LogMapa map[string]Log

type Log struct {
	LogName string
	LogText string
	LogTime time.Time
}

type ToDo struct {
	Title     string
	Text      string
	UpdatedAt time.Time
	CreatedAt time.Time
	Done      bool
}
