package main

import "time"

type TaskManager struct {
	tasks []Task
	events []Event
}

func (tm *TaskManager) AddEvent(userInput, description, errorMsg string) {
	tm.events = append(tm.events, Event{
		UserInput: userInput,
		Description: description,
		Error: errorMsg,
		CreatedAt: time.Now(),
	})
}

func (tm *TaskManager) GetEvents() []Event {
	return tm.events
}

func (tm *TaskManager) AddTask(title string, description string) {
	tm.AddEvent("add " + title + " " + description, "Task added successfully", "")
	tm.tasks = append(tm.tasks, Task{
		Title: title,
		Description: description,
		Completed: false,
		CreatedAt: time.Now(),
		CompletedAt: nil,
	})
}

func (tm *TaskManager) GetAllTasks() []Task {
	tm.AddEvent("list", "Listed all tasks", "")
	return tm.tasks
}

func (tm *TaskManager) MarkTaskAsCompleted(title string) {
	for i := range tm.tasks {
		if tm.tasks[i].Title == title {
			tm.tasks[i].Completed = true
			now := time.Now()
			tm.tasks[i].CompletedAt = &now
			tm.AddEvent("done " + title, "Task marked as completed", "")
			return
		}
	}
	tm.AddEvent("done " + title, "", "Task not found")
}

func (tm *TaskManager) DeleteTaskByTitle(title string) {
	for i := range tm.tasks {
		if tm.tasks[i].Title == title {
			tm.tasks = append(tm.tasks[:i], tm.tasks[i+1:]...)
			tm.AddEvent("del " + title, "Task deleted successfully", "")
			return
		}
	}
	tm.AddEvent("del " + title, "", "Task not found")
}
