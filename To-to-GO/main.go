package main

import(
    "github.com/gin-gonic/gin"
	"todoApp/database"
    "todoApp/service"
)


func main(){
database.ConnectDB()

r:=gin.Default()

r.POST("/addTask",service.CreateTask)
r.GET("/getTasks",service.GetTasks)
r.GET("/getTask/:id",service.GetTask)
r.DELETE("/removeTask/:id",service.DeleteTask)

err := r.Run(":8080")
	if err != nil {
		panic(err)
	}

}