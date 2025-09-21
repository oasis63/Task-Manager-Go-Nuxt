package main

import (
    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "net/http"
)

type Task struct {
    ID        int    `json:"id"`
    Title     string `json:"title"`
    Completed bool   `json:"completed"`
}

var tasks = []Task{
    {ID: 1, Title: "Learn Nuxt.js", Completed: false},
    {ID: 2, Title: "Build Go API", Completed: false},
}

func main() {
    r := gin.Default()

    // Enable CORS for all origins
    r.Use(cors.Default())

    // Get all tasks
    r.GET("/tasks", func(c *gin.Context) {
        c.JSON(http.StatusOK, tasks)
    })

    // Add a task
    r.POST("/tasks", func(c *gin.Context) {
        var newTask Task
        if err := c.BindJSON(&newTask); err == nil {
            newTask.ID = len(tasks) + 1
            tasks = append(tasks, newTask)
            c.JSON(http.StatusCreated, newTask)
        }
    })

    // Toggle task completion
    r.PUT("/tasks/:id", func(c *gin.Context) {
        // TODO: Implement update logic
    })

    r.Run(":8081") // run on http://localhost:8081
}
