package service

import (
	"context"

	"github.com/gin-gonic/gin"

	"todoApp/database"
	"todoApp/model"

)

func CreateTask(c *gin.Context) {
	var task model.Task

	if err := c.BindJSON(&task); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	query := "INSERT INTO Task (title) VALUES ($1) RETURNING id,title,completed"

	err := database.DB.QueryRow(context.Background(), query, task.Title).Scan(&task.ID, &task.Title, &task.Completed)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, task)
}

func GetTasks(c *gin.Context) {
	selectQuery := "SELECT * FROM Task"

	rows, err := database.DB.Query(context.Background(), selectQuery)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var tasks []model.Task

	for rows.Next() {
		var task model.Task
		err = rows.Scan(&task.ID, &task.Title, &task.Completed)
		if err != nil {
			panic(err)
		}
		tasks = append(tasks, task)
	}
	c.JSON(200, tasks)
}

func GetTask(c *gin.Context) {
	id := c.Param("id")
	query := "SELECT * FROM Task WHERE id=$1"
	var t model.Task
	err := database.DB.QueryRow(context.Background(), query, id).Scan(&t.ID, &t.Title, &t.Completed)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, t)
}

func UpdateTask(c *gin.Context) {
	var t model.Task
	id := c.Param("id")
	if err := c.BindJSON(&t); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	updateQuery := `UPDATE Task SET title=$1, completed=$2 WHERE id=$3 RETURNING id, title, completed`
	err := database.DB.QueryRow(context.Background(), updateQuery, t.Title, t.Completed, id).Scan(&t.ID, &t.Title, &t.Completed)
	if err != nil {
		c.JSON(404, gin.H{"error": "Task not found"})
		return
	}
	c.JSON(200, t)
}

func DeleteTask(c *gin.Context) {
	id := c.Param("id")

	_, err := database.DB.Exec(context.Background(), "DELETE FROM Task WHERE id=$1", id)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Task deleted"})
}