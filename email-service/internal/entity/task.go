package entity

import "time"

type Task struct {
	Title       string
	CreatedAt   time.Time
	CompletedAt *time.Time
}
