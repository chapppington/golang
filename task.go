package main

import "time"

type Task struct {
	Title string
	Description string
	Completed bool
	CreatedAt time.Time
	CompletedAt *time.Time
}

type Event struct {
	UserInput string
	Description string
	Error string
	CreatedAt time.Time
}