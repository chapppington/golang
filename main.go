package main

import (
	"bufio"
	"os"
	"strings"
	
	"github.com/k0kubun/pp"
)

func main() {
	pp.Println("Welcome to the Task Manager")

	taskManager := TaskManager{}
	reader := bufio.NewReader(os.Stdin)

	for {
		pp.Println("Enter a command:")
		command, _ := reader.ReadString('\n')
		command = strings.TrimSpace(command)
		parts := strings.Fields(command)
		if len(parts) == 0 {
			continue
		}
		cmd := parts[0]

		switch cmd {
		case "add":
			if len(parts) < 3 {
				pp.Println("Usage: add {title} {description}")
				taskManager.AddEvent(command, "", "Invalid add command format")
			} else {
				title := parts[1]
				description := strings.Join(parts[2:], " ")
				taskManager.AddTask(title, description)
				pp.Println("Task added successfully!")
			}
		case "list":
			pp.Println(taskManager.GetAllTasks())
		case "done":
			if len(parts) != 2 {
				pp.Println("Usage: done {title}")
				taskManager.AddEvent(command, "", "Invalid done command format")
			} else {
				title := parts[1]
				taskManager.MarkTaskAsCompleted(title)
				pp.Println("Task marked as completed!")
			}
		case "del":
			if len(parts) != 2 {
				pp.Println("Usage: del {title}")
				taskManager.AddEvent(command, "", "Invalid del command format")
			} else {
				title := parts[1]
				taskManager.DeleteTaskByTitle(title)
				pp.Println("Task deleted!")
			}
		case "help":
			pp.Println("Available commands:")
			pp.Println("add {title} {description} - add a new task")
			pp.Println("list - list all tasks")
			pp.Println("done {title} - mark a task as completed")
			pp.Println("del {title} - delete a task")
			pp.Println("events - show all events")
			pp.Println("help - show this help message")
			pp.Println("exit - exit the program")
			taskManager.AddEvent("help", "Help displayed", "")
		case "events":
			pp.Println(taskManager.GetEvents())
			taskManager.AddEvent("events", "Events displayed", "")
		case "exit":
			pp.Println("Exiting the program...")
			taskManager.AddEvent("exit", "Program exited", "")
			return

		default:
			pp.Println("Invalid command. Type 'help' for available commands.")
			taskManager.AddEvent(command, "", "Invalid command")
		}
	}
}