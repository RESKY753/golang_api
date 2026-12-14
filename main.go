package main

import (
	"github.com/RESKY753/golang_api/models"
	"github.com/gin-gonic/gin"
	"github.com/RESKY753/golang_api/routes"
)

func main(){

	r := gin.Default()
	
	models.ConnectDatabase()

	routes.SetupRoutes(r)

	r.Run()

}