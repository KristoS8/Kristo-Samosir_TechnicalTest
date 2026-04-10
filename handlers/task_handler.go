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

	// GET ID tidak ditemukan (status 200)
	if task == nil {
		return c.Status(404).JSON(fiber.Map{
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

	if task.Title == "" {

		//validasi input
		return c.Status(400).JSON(fiber.Map{
			"error": "title is required",
		})
	}

	// improvement validation input
	if len(task.Title) < 3 {
		return c.Status(400).JSON(fiber.Map{
			"error": "title must be at least 3 characters",
		})
	}

	// Response POST masih ID = 0
	newTask := store.AddTask(task)

	return c.JSON(newTask)
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, _ := strconv.Atoi(idParam)

	deleted := store.DeleteTask(id)

	// DELETE ID tidak ditemukan tapi tetap sukses 200
	if !deleted {
		return c.Status(404).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(fiber.Map{
		"message": "deleted",
	})
}
