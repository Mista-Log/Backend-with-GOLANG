package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	store := NewTodoStore()
	store.Create("Learn Gin")
	store.Create("Add Swagger docs")
	store.Create("Ship the Todo API")

	r := gin.Default()

	r.GET("/todos", listTodos(store))
	r.GET("/todos/:id", getTodo(store))
	r.POST("/todos", createTodo(store))
	r.PUT("/todos/:id", replaceTodo(store))
	r.PATCH("/todos/:id", patchTodo(store))
	r.DELETE("/todos/:id", deleteTodo(store))

	fmt.Println("Todo API (Gin) listening on http://localhost:8080")
	fmt.Println("See README.md for a full curl walkthrough.")
	r.Run(":8080")
}
