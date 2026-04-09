package handlers

import (
	"strconv"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, _ := strconv.Atoi(idParam)

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(200).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return err
	}

	store.AddTask(task)

	return c.JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, _ := strconv.Atoi(idParam)

	store.DeleteTask(id)

	return c.JSON(fiber.Map{
		"message": "deleted",
	})
}


//perbaikan
func FixGetTasks(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	task := store.GetTaskByID(id)
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}

func FixCreateTask(c *fiber.Ctx) error {
	var req models.CreateTaskRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Title == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "title is required",
		})
	}

	if req.Done == nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "done is required",
		})
	}

	task := models.Task{
		ID:    len(store.Tasks) + 1,
		Title: req.Title,
		Done:  *req.Done,
	}

	store.AddTask(task)

	return c.Status(201).JSON(fiber.Map{
		"message": "task created",
		"data":    task,
	})
}

func FixDeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	task := store.GetTaskByID(id)
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	store.DeleteTask(id)

	return c.Status(200).JSON(fiber.Map{
		"message": "task deleted",
	})
}