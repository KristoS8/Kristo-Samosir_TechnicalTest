package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

var nextID = 3

func GetAllTasks() []models.Task {
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	for _, t := range Tasks {
		if t.ID == id {
			return &t
		}
	}
	return nil
}

// Bug Id tidak auto increment
func AddTask(task models.Task) models.Task {
	
	task.ID = nextID
	nextID++

	Tasks = append(Tasks, task)

	return task
}

// DELETE ID tidak ditemukan tapi tetap sukses 200
func DeleteTask(id int) bool {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}
