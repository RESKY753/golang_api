package main

import (
	"github.com/RESKY753/golang_api/controller/nilaicontroller"
	"github.com/RESKY753/golang_api/models"
	"github.com/gin-gonic/gin"
)

func main(){

	r := gin.Default()
	models.ConnectDatabase()

	r.GET("/api/nilai", nilaicontroller.Index)
	r.POST("/api/nilai/create", nilaicontroller.Create)
	r.GET("/api/nilai/edit/:id", nilaicontroller.Edit)
	r.PUT("/api/nilai/update/:id", nilaicontroller.Update)
	r.DELETE("/api/nilai/delete/:id", nilaicontroller.Delete)

	r.Run()

}