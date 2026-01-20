package handlers

import (
	"net/http"
	"strconv"

	"rajaswa/iti-doors/models"

	"github.com/gin-gonic/gin"
)

// GetAllRooms godoc
// @Summary Get all rooms
// @Description Retrieve all rooms from database
// @Tags Rooms
// @Produce json
// @Success 200 {object} models.ApiResponse{data=[]models.Room} "Rooms list"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /rooms [get]
func GetAllRooms(c *gin.Context) {
	rooms, err := roomRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch rooms",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   rooms,
	})
}

// GetRoomByID godoc
// @Summary Get room by ID
// @Description Retrieve a specific room by ID
// @Tags Rooms
// @Produce json
// @Param id path int true "Room ID"
// @Success 200 {object} models.ApiResponse{data=models.Room} "Room detail"
// @Failure 400 {object} models.ApiResponse "Invalid ID"
// @Failure 404 {object} models.ApiResponse "Room not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /rooms/{id} [get]
func GetRoomByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid room ID"})
		return
	}

	room, err := roomRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch room",
		})
		return
	}

	if room == nil {
		c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   room,
	})
}

// CreateRoom godoc
// @Summary Create new room
// @Description Create a new room (admin only)
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param room body models.Room true "Room data"
// @Success 201 {object} models.ApiResponse{data=models.Room} "Room created"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 403 {object} models.ApiResponse "Forbidden"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /rooms [post]
func CreateRoom(c *gin.Context) {
	var newRoom models.Room
	if err := c.BindJSON(&newRoom); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid request body"})
		return
	}

	createdRoom, err := roomRepo.Create(&newRoom)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to create room",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "Room created successfully",
		"data":    createdRoom,
	})
}

// UpdateRoom godoc
// @Summary Update room
// @Description Update an existing room (admin only)
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Room ID"
// @Param room body models.Room true "Updated room data"
// @Success 200 {object} models.ApiResponse{data=models.Room} "Room updated"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 403 {object} models.ApiResponse "Forbidden"
// @Failure 404 {object} models.ApiResponse "Room not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /rooms/{id} [put]
func UpdateRoom(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid room ID"})
		return
	}

	var updatedRoom models.Room
	if err := c.BindJSON(&updatedRoom); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid request body"})
		return
	}

	room, err := roomRepo.Update(id, &updatedRoom)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to update room",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Room updated successfully",
		"data":    room,
	})
}

// DeleteRoom godoc
// @Summary Delete room
// @Description Delete a room (admin only)
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Param id path int true "Room ID"
// @Success 200 {object} models.ApiResponse "Room deleted"
// @Failure 400 {object} models.ApiResponse "Invalid ID"
// @Failure 403 {object} models.ApiResponse "Forbidden"
// @Failure 409 {object} models.ApiResponse "Cannot delete - has bookings"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /rooms/{id} [delete]
func DeleteRoom(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid room ID"})
		return
	}

	success, err := roomRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to delete room",
		})
		return
	}

	if !success {
		c.JSON(http.StatusConflict, gin.H{
			"status":  false,
			"message": "Cannot delete room with existing bookings",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Room deleted successfully",
	})
}
