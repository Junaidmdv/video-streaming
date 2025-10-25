package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/junaidmdv/vedio-stream/handler"
)

func main() {

	if err := os.MkdirAll(handler.UploadPath, os.ModePerm); err != nil {
		log.Fatal("Failed to create upload directory:", err)
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	router := gin.Default()
	router.MaxMultipartMemory = handler.MaxUploadSize


	router.StaticFile("/", "./index.html")
	router.POST("/api/v1/video/upload", handler.UploadVideoHandler)
	router.GET("/api/v1/videos", handler.ListVideosHandler)
	router.DELETE("/api/v1/video/:name", handler.DeleteVideoHandler)
	router.GET("/api/v1/video/stream/:name", handler.StreamVideoHandler)

	if err := router.Run(os.Getenv("PORT")); err != nil {
		log.Fatal("Failed to start server:", err)
	}

}
