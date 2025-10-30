package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

// We define a new "type" called Task
type Task struct {
	// ID will be encoded/decoded as "id" when working with JSON
	ID int64 `json:"id"`

	// Title will be encoded/decoded as "title" when working with JSON
	Title string `json:"title"`

	// Done will be encoded/decoded as "done" when working with JSON
	Done bool `json:"done"`
}

const tasksFile = "tasks.json"

func main() {
	// Create a new Fiber instance
	app := fiber.New()

	// Static files
	app.Static("/", "./web")

	// API endpoints
	app.Get("/api/tasks", getTasks)
	app.Post("/api/tasks", createTask)
	app.Patch("/api/tasks/:id", updateTask)
	app.Delete("/api/tasks/:id", deleteTask)

	// Starts the server
	log.Fatal(app.Listen(":3000"))
}

// loadTasks reads the tasks from the JSON file
func loadTasks() ([]Task, error) {
	// Read the tasks from the JSON file
	fileBytes, err := os.ReadFile(tasksFile)

	// If the file doesn't exist, return an empty Task slice
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}

	// If we got another error
	if err != nil {
		return nil, err
	}

	// If the file is empty, return an empty tasks slice
	if len(bytes.TrimSpace(fileBytes)) == 0 {
		return []Task{}, nil
	}

	// This will hold the parsed tasks
	var tasks []Task

	// Parse the JSON data into the tasks variable
	if err := json.Unmarshal(fileBytes, &tasks); err != nil {
		return []Task{}, nil
	}

	// Return the tasks and no error
	return tasks, nil
}

// saveTasks writes the tasks to the JSON file
func saveTasks(tasks []Task) error {
	// Open the file for writing
	file, err := os.Create(tasksFile)
	if err != nil {
		return err
	}

	// defer file.Close() ensures the file is close ONLY when the function returns.
	defer file.Close()

	// Create a JSON encoder that writes to the file
	encoder := json.NewEncoder(file)
	// SetIndent makes the JSON pretty-printed with identation
	encoder.SetIndent("", "  ")

	// Writes the tasks to the JSON file
	return encoder.Encode(tasks)
}

// getTasks handles GET /api/tasks requests
func getTasks(c *fiber.Ctx) error {
	// Load tasks from the JSON file
	tasks, err := loadTasks()

	// Return a 500 and a JSON error message
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Return the tasks as JSON
	return c.JSON(tasks)
}

// createTask handles POST /api/tasks requests
func createTask(c *fiber.Ctx) error {
	// Initialize a struct to hold the incoming body JSON task
	var bodyTask struct {
		Title string `json:"title"`
	}

	// Parse the JSON body into the task struct
	if err := c.BodyParser(&bodyTask); err != nil || bodyTask.Title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "missing title",
		})
	}

	// Load existing tasks from the JSON file
	tasks, err := loadTasks()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Create a new task with a unique ID and append it to the tasks slice.
	newTask := Task{
		ID:    time.Now().UnixNano(),
		Title: bodyTask.Title,
		Done:  false,
	}
	tasks = append(tasks, newTask)

	// Save the updated tasks slice back to the JSON file
	if err := saveTasks(tasks); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Return the newly created task with a 201 status code
	return c.Status(fiber.StatusCreated).JSON(newTask)
}

// updateTask handles PATCH /api/tasks/:id requests
func updateTask(c *fiber.Ctx) error {
	// Get task id from URL
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Init a struct to hold the incoming JSON task updated fields
	// Using pointers allows us to distinguish between "not provided" and "zero value"
	// For example: if Done is false, we need to know if the user meant to set it
	//							to false or just didn't provided the field at all.
	var bodyTask struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}

	// Parse the JSON body into the task struct
	if err := c.BodyParser(&bodyTask); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Load existing tasks from the JSON file
	tasks, err := loadTasks()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Use a pointer to the updated task to return it later
	var updated *Task

	// Iterate through the tasks to find the one with the matching ID param
	for index := range tasks {
		if tasks[index].ID == int64(id) {
			// If we find the task, update its fields
			if bodyTask.Done != nil {
				// Use * to dereference the pointer and get the actual bool value
				tasks[index].Done = *bodyTask.Done
			}
			if bodyTask.Title != nil {
				// Use * to dereference the pointer and get the actual string value
				tasks[index].Title = *bodyTask.Title
			}

			// Set the updated pointer to the address of the modified task
			// We use &tasks[index] to get the pointer of the task in the slice
			updated = &tasks[index]

			// Break out of loop after found task is updated
			break
		}
	}

	// If task was not found by the id
	if updated == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	// Save the updated tasks slice back to the JSON file
	if err := saveTasks(tasks); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Return the updated task
	return c.JSON(updated)
}

// deleteTask handles DELETE /api/tasks/:id requests
func deleteTask(c *fiber.Ctx) error {
	// Get task id from URL
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Load existing tasks from the JSON file
	tasks, err := loadTasks()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Flag to track we found the task to delete
	found := false

	// Create a new slice to hold the tasks that are not being deleted
	filteredTasks := tasks[:0]

	// Iterate through the tasks and copy over those that don't match the id.
	for _, task := range tasks {
		if task.ID == int64(id) {
			// If we find the task to delete, set found to true and skip adding this
			// one to the filteredTasks and continue the loop
			found = true
			continue
		}

		// Add the task to the filtered list if it's not the one being deleted
		filteredTasks = append(filteredTasks, task)
	}

	if !found {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "not found",
		})
	}

	// Save the updated tasks slice back to the JSON file
	if err := saveTasks(filteredTasks); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Return a success response
	return c.JSON(fiber.Map{
		"ok": true,
	})
}
