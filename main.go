package main

import "github.com/gin-gonic/gin"

func main() {
  router := gin.Default()
  router.GET("/sample", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "pong",
    })
  })
  router.Run("localhost:8080") // デフォルトで0.0.0.0:8080で待機します
}