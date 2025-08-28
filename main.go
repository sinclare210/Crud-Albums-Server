package main

import (
	"net/http"
	"server/db"
	"server/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	server.GET("/album", getAlbum)
	server.GET("/album/:id", getAlbumById)
	server.PUT("/album/:id", updateAlbum)
	server.DELETE("/album/:id", deleteAlbumById)
	server.POST("/album", createAlbum)
	
	server.Run(":8080")
}

func getAlbum(context *gin.Context) {
	albums, err := models.GetAlbum()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Database error"})
		return
	}

	context.JSON(http.StatusAccepted, gin.H{"message": "active", "album": albums})

}

func createAlbum(context *gin.Context) {
	var album models.Album

	err := context.ShouldBindJSON(&album)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Ivalid Input"})
		return
	}

	err = album.Save()
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not store data", "err": err})
		return
	}

	context.JSON(http.StatusAccepted, gin.H{"message": "album created"})

}

func getAlbumById(context *gin.Context) {
	id,err := strconv.ParseInt(context.Param("id"),10,64)
	if err != nil{
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input", "err": err})
	}

	album,err := models.GetAlbumById(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Database error"})
		return
	}

	context.JSON(http.StatusAccepted, gin.H{"message": "active", "album": album})
	
}

func updateAlbum(context *gin.Context){
	id,err := strconv.ParseInt(context.Param("id"),10,64)
	if err != nil{
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input", "err": err})
		return
	}

	var album models.Album
	
	err = context.ShouldBindJSON(&album)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Ivalid Input"})
		return
	}

	err = album.UpdateAlbum(id)
	if err != nil{
		context.JSON(http.StatusBadRequest, gin.H{"message": "Error from update"})
		return
	}
	context.JSON(http.StatusAccepted, gin.H{"message": "Updated"})
}

func deleteAlbumById(context *gin.Context){
	id,err := strconv.ParseInt(context.Param("id"),10,64)
	if err != nil{
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input", "err": err})
	}

	err = models.DeleteAlbum(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Database error"})
		return
	}

	context.JSON(http.StatusAccepted, gin.H{"message": "Deleted"})
}
