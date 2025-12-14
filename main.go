package main

import (
	"gin-fleamarket/controllers"
	"gin-fleamarket/models"
	"gin-fleamarket/repositories"
	"gin-fleamarket/services"

	"github.com/gin-gonic/gin"
)

func main() {
 items := []models.Item{
	{ID: 1, Name: "商品1", Price: 100, Description: "説明1", SoldOut: false},
	{ID: 2, Name: "商品2", Price: 200, Description: "説明2", SoldOut: true},
	{ID: 3, Name: "商品3", Price: 300, Description: "説明3", SoldOut: false},
	}

	itemRepository := repositories.NewItemMemoryRepository(items)
	itemService := services.NewItemService(itemRepository)
	itemController := controllers.NewItemController(itemService)

	router := gin.Default()
	router.GET("/items", itemController.FindAll)
	router.GET("/items/:id", itemController.FindById)
	router.POST("/items", itemController.Create)
	router.Run("localhost:8080")
}