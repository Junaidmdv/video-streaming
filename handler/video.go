package handler

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	UploadPath    = "./uploads"
	MaxUploadSize = 100 << 20 // 100 MB
)

func UploadVideoHandler(c *gin.Context) {
	file, err := c.FormFile("video")
	log.Println(err)
	if err != nil {
		c.JSON(http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: "No file provided or error retrieving file ",
		})
		return
	}

	if file.Size > MaxUploadSize {
		c.JSON(http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: fmt.Sprintf("File too large. Max size is %d MB", MaxUploadSize/(1<<20)),
		})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	validExts := map[string]bool{
		".mp4":  true,
		".avi":  true,
		".mov":  true,
		".mkv":  true,
		".webm": true,
		".flv":  true,
	}

	if !validExts[ext] {
		c.JSON(http.StatusBadRequest, UploadResponse{
			Success: false,
			Message: "Invalid file type. Allowed: mp4, avi, mov, mkv, webm, flv",
		})
		return
	}

	timestamp := time.Now().Unix()
	filename := fmt.Sprintf("%d_%s", timestamp, file.Filename)
	savePath := filepath.Join(UploadPath, filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, UploadResponse{
			Success: false,
			Message: "Failed to save file: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, UploadResponse{
		Success:  true,
		Message:  "Video uploaded successfully",
		Filename: filename,
		Size:     file.Size,
	})
}

func StreamVideoHandler(c *gin.Context) {
	filename := c.Param("name")

	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid filename",
		})
		return
	}

	filepath := filepath.Join(UploadPath, filename)

	fileInfo, err := os.Stat(filepath)
	if err != nil || os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Video not found",
		})
		return
	}

	file, err := os.Open(filepath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to open file",
		})
		return
	}
	defer file.Close()

	c.Header("Content-Type", getContentType(filename))
	c.Header("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))
	c.Header("Cache-Control", "public, max-age=86400")
	c.Status(http.StatusOK)
	io.Copy(c.Writer, file)
}

func ListVideosHandler(c *gin.Context) {
	entries, err := os.ReadDir(UploadPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ListResponse{
			Success: false,
			Videos:  []VideoInfo{},
			Count:   0,
		})
		return
	}

	var videos []VideoInfo

	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			videos = append(videos, VideoInfo{
				Filename: entry.Name(),
				Size:     info.Size(),
			})
		}
	}

	c.JSON(http.StatusOK, ListResponse{
		Success: true,
		Videos:  videos,
		Count:   len(videos),
	})
}

func DeleteVideoHandler(c *gin.Context) {
	filename := c.Param("name")

	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		c.JSON(http.StatusBadRequest, DeleteResponse{
			Success: false,
			Message: "Invalid filename",
		})
		return
	}

	filepath := filepath.Join(UploadPath, filename)

	if _, err := os.Stat(filepath); err != nil || os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, DeleteResponse{
			Success: false,
			Message: "Video not found",
		})
		return
	}

	if err := os.Remove(filepath); err != nil {
		c.JSON(http.StatusInternalServerError, DeleteResponse{
			Success: false,
			Message: "Failed to delete file: " + err.Error(),
		})
		return
	}

	log.Printf("Video deleted: %s\n", filename)
	c.JSON(http.StatusOK, DeleteResponse{
		Success: true,
		Message: "Video deleted successfully",
	})
}

func getContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	contentTypes := map[string]string{
		".mp4":  "video/mp4",
		".avi":  "video/x-msvideo",
		".mov":  "video/quicktime",
		".mkv":  "video/x-matroska",
		".webm": "video/webm",
		".flv":  "video/x-flv",
	}

	if ct, exists := contentTypes[ext]; exists {
		return ct
	}

	return "video/mp4"
}
