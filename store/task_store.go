package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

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

func AddTask(task models.Task) {
	Tasks = append(Tasks, task)
}

func DeleteTask(id int) {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
		}
	}
}


//perbaikan
func FixGetTaskByID(id int) *models.Task {
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

func getNextID() int {
	maxID := 0
	for _, t := range Tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}
func FixAddTask(task models.Task) models.Task {
	task.ID = getNextID()
	Tasks = append(Tasks, task)
	return task
}

func FixDeleteTask(id int) bool {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}