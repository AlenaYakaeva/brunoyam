package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ToDoList struct {
	Owner    string        `json:"Owner"`
	ListName string        `json:"ListName"`
	Tasks    map[int]*Task `json:"Tasks"`
}

type Task struct {
	Order       int    `json:"taskOrder"`
	IsDone      bool   `json:"taskIsDone"`
	Description string `json:"taskDescription"`
}

var (
	ErrorAddTask    error = errors.New("Задача с таким номером уже существует.")
	ErrorUpdateTask error = errors.New("Невозможно обновить несуществующую задачу.")
	ErrorDeleteTask error = errors.New("Невозможно удалить несуществующую задачу.")
	ErrorSearchTask error = errors.New("Задача с таким номером не существует.")
)

func main() {
	fmt.Println("Start!")
	r := gin.Default()

	tasks := make(map[int]*Task, 10)
	// tasks := map[int]Task{}

	var list ToDoList = ToDoList{
		Owner:    "Иванов Иван",
		ListName: "Уборка",
		Tasks:    tasks,
	}

	//Получить список задач
	r.GET("/tasks", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, list.Tasks)
	})

	//Создать новую задачу в списке
	r.POST("/tasks", func(ctx *gin.Context) {
		var task Task
		err := ctx.ShouldBindBodyWithJSON(&task)
		if err != nil {
			ctx.AbortWithError(http.StatusBadRequest, err)
			return
		}
		_, ok := list.Tasks[task.Order]
		if ok {
			ctx.AbortWithError(http.StatusBadRequest, ErrorAddTask)
			return
		}
		list.Tasks[task.Order] = &task

		ctx.JSON(http.StatusCreated, list)
	})
	//Обновить информацию о задаче по ее ID
	r.PUT("/tasks/:id", func(ctx *gin.Context) {
		Order, _ := strconv.Atoi(ctx.Param("id"))
		var task Task
		err := ctx.ShouldBindBodyWithJSON(&task)
		if err != nil {
			ctx.AbortWithError(http.StatusBadRequest, err)
			return
		}
		_, ok := list.Tasks[Order]
		if !ok {
			ctx.AbortWithError(http.StatusBadRequest, ErrorUpdateTask)
			return
		}
		list.Tasks[Order].Description = task.Description
		ctx.JSON(http.StatusAccepted, list)

	})
	//Удалить задачу по ее ID
	r.DELETE("/tasks/:id", func(ctx *gin.Context) {
		Order, _ := strconv.Atoi(ctx.Param("id"))

		var task Task
		err := ctx.ShouldBindBodyWithJSON(&task)
		if err != nil {
			ctx.AbortWithError(http.StatusBadRequest, err)
			return
		}
		_, ok := list.Tasks[Order]
		if !ok {
			ctx.AbortWithError(http.StatusBadRequest, ErrorDeleteTask)
			return
		}
		delete(list.Tasks, Order)
		// ctx.JSON(http.StatusNoContent, list) //если передавать этот статус, то выводить результат для подтверждения здесь
		ctx.JSON(http.StatusAccepted, list)

	})
	//Получить информацию о задаче по ее ID
	r.GET("/tasks/:id", func(ctx *gin.Context) {
		Order, _ := strconv.Atoi(ctx.Param("id"))
		var task Task
		err := ctx.ShouldBindBodyWithJSON(&task)
		if err != nil {
			ctx.AbortWithError(http.StatusBadRequest, err)
			return
		}
		_, ok := list.Tasks[Order]
		if !ok {
			ctx.AbortWithError(http.StatusBadRequest, ErrorSearchTask)
			return
		}
		ctx.JSON(http.StatusAccepted, list.Tasks[Order])
	})

	r.Run(":8080")
}
