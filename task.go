package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type task struct {
	Name       string `json:"name"`
	TaskGoal   string `json:"taskGoal"`
	TaskStatus string `json:"taskStatus"`
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || !os.IsNotExist(err)
}

func addTask(name, goal string) {
	path := "C:/Users/fofana/Desktop/taskManager/tasks.json"

	var tasks []task

	// Load tasks from file if it exists
	if fileExists(path) {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("Erreur lecture: %v\n", err)
		} else {
			json.Unmarshal(data, &tasks)
		}
	}

	newTask := task{
		Name:       name,
		TaskGoal:   goal,
		TaskStatus: "[]",
	}

	// Append new task
	tasks = append(tasks, newTask)

	// Save back to file
	data, _ := json.MarshalIndent(tasks, "", "  ")
	err := os.WriteFile(path, data, 0644)
	if err != nil {
		fmt.Printf("Erreur écriture: %v\n", err)
	}

	fmt.Println("Tâches:", tasks)
}
