package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	Id          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func createJSON() {
	if _, err := os.Stat("tasks.json"); os.IsNotExist(err) {
		err := os.WriteFile("tasks.json", []byte("[]"), 0644)
		if err != nil {
			fmt.Println("error writing tasks.json", err)
		}
	}
}

func loadTasks() []Task {
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return []Task{}
	}
	if len(data) == 0 {
		fmt.Println("No tasks found")
		return []Task{}
	}

	var tasks []Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("Error unmarshalling file:", err)
		return []Task{}
	}
	return tasks
}

func nextTaskId(tasks []Task) int {

	if len(tasks) == 0 {
		return 1
	}
	lastId := tasks[len(tasks)-1].Id
	return lastId + 1
}

func addTask(description string) {
	tasks := loadTasks()

	newTask := Task{
		Id:          nextTaskId(tasks),
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	tasks = append(tasks, newTask)
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Error encoding tasks::", err)
		return
	}

	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		fmt.Println("Error saving to file:", err)
	}
	fmt.Printf("Task added successfully (ID: %d)\n", newTask.Id)

}

func listTask() {
	tasks := loadTasks()
	for _, task := range tasks {
		fmt.Println("ID: ", task.Id)
		fmt.Println("Description: ", task.Description)
		fmt.Println("Status: ", task.Status)
		fmt.Println("CreatedAt: ", task.CreatedAt)
		fmt.Println("UpdatedAt: ", task.UpdatedAt)
		fmt.Println(strings.Repeat("-", 80))
	}
}

func listTaskByStatus(status string) {
	tasks := loadTasks()
	for _, task := range tasks {
		if task.Status == status {
			fmt.Println("ID: ", task.Id)
			fmt.Println("Description: ", task.Description)
			fmt.Println("Status: ", task.Status)
			fmt.Println("CreatedAt: ", task.CreatedAt)
			fmt.Println("UpdatedAt: ", task.UpdatedAt)
			fmt.Println(strings.Repeat("-", 80))
		}
	}

}

func deleteTask(taskId int) {
	tasks := loadTasks()
	var found bool

	for i := range tasks {
		if tasks[i].Id == taskId {
			found = true
			tasks = append(tasks[:i], tasks[i+1:]...)
			break
		}
	}

	if !found {
		fmt.Printf("Task not found (ID: %d)\n", taskId)
		return
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Error encoding tasks::", err)
		return
	}
	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		fmt.Println("Error saving to file:", err)
		return
	}
	fmt.Printf("Task deleted successfully (ID: %d)\n", taskId)

}

func updateTask(taskId int, description string) {
	tasks := loadTasks()
	var found bool
	for i := range tasks {
		if tasks[i].Id == taskId {
			found = true
			tasks[i].Description = description
			tasks[i].UpdatedAt = time.Now()
			break
		}
	}
	saveAfterUpdate(found, tasks, taskId)

	fmt.Printf("Task updated successfully (ID: %d)\n", taskId)
}

func markTaskStatus(id int, status string) {
	tasks := loadTasks()
	var found bool
	for i := range tasks {
		if tasks[i].Id == id {
			found = true
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()
			break
		}
	}
	saveAfterUpdate(found, tasks, id)

	fmt.Printf("Task marked as %s (ID: %d)\n", status, id)
}

func saveAfterUpdate(found bool, tasks []Task, id int) {
	if !found {
		fmt.Printf("Task not found (ID: %d)\n", id)
		return
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Error encoding tasks::", err)
		return
	}
	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		fmt.Println("Error saving to file:", err)
		return
	}

}

func main() {
	createJSON()
	if len(os.Args) < 2 {
		fmt.Println("Usage: task-cli help")
		return
	}
	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: task-cli add <description>")
			return
		}
		taskDescription := os.Args[2]
		addTask(taskDescription)
	case "list":
		if len(os.Args) == 2 {
			listTask()
			return
		}
		status := os.Args[2]
		listTaskByStatus(status)
	case "statuses":
		fmt.Println("task-cli list todo")
		fmt.Println("task-cli list in-progress")
		fmt.Println("task-cli list done")
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: task-cli delete <task id>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("Error converting task id to int: %s\n", os.Args[2])
			return
		}
		deleteTask(id)
	case "update":
		if len(os.Args) < 4 {
			fmt.Println("Usage: task-cli update <task id> <description>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("Error converting task id to int: %s\n", os.Args[2])
			return
		}
		description := os.Args[3]
		updateTask(id, description)
	case "mark-done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: task-cli mark-done <task id>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("Error converting task id to int: %s\n", os.Args[2])
			return
		}
		markTaskStatus(id, "done")
	case "mark-in-progress":
		if len(os.Args) < 3 {
			fmt.Println("Usage: task-cli mark-done <task id>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Printf("Error converting task id to int: %s\n", os.Args[2])
			return
		}
		markTaskStatus(id, "in-progress")

	case "help":
		fmt.Println("Add a new task: task-cli add 'Test Task'")
		fmt.Println("List all tasks: task-cli list")
		fmt.Println("List all available statuses: task-cli statuses")
		fmt.Println("List by status: task-cli list <status>")
		fmt.Println("Delete a task: task-cli delete <id>")
		fmt.Println("Update a task: task-cli update <id> <description>")
		fmt.Println("Mark as done: task-cli mark-done <id>")
		fmt.Println("Mark as In-Progress: task-cli mark-in-progress <id>")
		return

	}
}
