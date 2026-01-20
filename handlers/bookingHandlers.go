package handlers

import (
	"net/http"
	"strconv"

	"rajaswa/iti-doors/models"

	"github.com/gin-gonic/gin"
)

// GetAllBookings godoc
// @Summary Get all bookings
// @Description Retrieve all bookings (requires authentication)
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ApiResponse{data=[]models.Booking} "Bookings list"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings [get]
func GetAllBookings(c *gin.Context) {
	bookings, err := bookingRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch bookings",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   bookings,
	})
}

// GetBookingByID godoc
// @Summary Get booking by ID
// @Description Retrieve a specific booking (requires authentication)
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param id path int true "Booking ID"
// @Success 200 {object} models.ApiResponse{data=models.Booking} "Booking detail"
// @Failure 400 {object} models.ApiResponse "Invalid ID"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 404 {object} models.ApiResponse "Booking not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings/{id} [get]
func GetBookingByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid booking ID"})
		return
	}

	booking, err := bookingRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch booking",
		})
		return
	}

	if booking == nil {
		c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "Booking not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   booking,
	})
}

// CreateBooking godoc
// @Summary Create new booking
// @Description Create a new booking (requires authentication)
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param booking body models.Booking true "Booking data"
// @Success 201 {object} models.ApiResponse{data=models.Booking} "Booking created"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 409 {object} models.ApiResponse "Booking conflict"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings [post]
func CreateBooking(c *gin.Context) {
	var newBooking models.Booking
	if err := c.BindJSON(&newBooking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid request body"})
		return
	}

	// Get userID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  false,
			"message": "User not authenticated",
		})
		return
	}

	// Get roomID by looking up room name
	rooms, err := roomRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch rooms",
		})
		return
	}

	var roomID int
	found := false
	for _, room := range rooms {
		if room.RoomName == newBooking.RoomName {
			roomID = room.ID
			found = true
			break
		}
	}

	if !found {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Room not found",
		})
		return
	}

	// Check for booking conflicts
	hasConflict, err := bookingRepo.CheckConflict(roomID, newBooking.CheckIn, newBooking.CheckOut)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to check booking conflicts",
		})
		return
	}

	if hasConflict {
		c.JSON(http.StatusConflict, gin.H{
			"status":  false,
			"message": "Booking conflict: Room is already booked for the selected time slot",
		})
		return
	}

	createdBooking, err := bookingRepo.Create(&newBooking, userID.(int), roomID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to create booking",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "Booking created successfully",
		"data":    createdBooking,
	})
}

// UpdateBooking godoc
// @Summary Update booking
// @Description Update an existing booking (requires authentication)
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Booking ID"
// @Param booking body models.Booking true "Updated booking data"
// @Success 200 {object} models.ApiResponse{data=models.Booking} "Booking updated"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 404 {object} models.ApiResponse "Booking not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings/{id} [put]
func UpdateBooking(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid booking ID"})
		return
	}

	var updatedBooking models.Booking
	if err := c.BindJSON(&updatedBooking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid request body"})
		return
	}

	// Get userID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  false,
			"message": "User not authenticated",
		})
		return
	}

	// Get roomID by looking up room name
	rooms, err := roomRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch rooms",
		})
		return
	}

	var roomID int
	found := false
	for _, room := range rooms {
		if room.RoomName == updatedBooking.RoomName {
			roomID = room.ID
			found = true
			break
		}
	}

	if !found {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Room not found",
		})
		return
	}

	booking, err := bookingRepo.Update(id, &updatedBooking, userID.(int), roomID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to update booking",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Booking updated successfully",
		"data":    booking,
	})
}

// ApproveBooking godoc
// @Summary Approve booking
// @Description Approve an existing booking (requires authentication)
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Booking ID"
// @Param booking body models.Booking true "Approve booking data"
// @Success 200 {object} models.ApiResponse{data=models.Booking} "Booking approved"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 404 {object} models.ApiResponse "Booking not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings/{id}/approve [patch]
func ApproveBooking(c* gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid booking ID"})
		return
	}

	// Get userID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  false,
			"message": "User not authenticated",
		})
		return
	}
	
	updatedBooking, err := bookingRepo.Approve(id, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to approve booking",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Booking approved successfully",
		"data":    updatedBooking,
	})
}

// RejectBooking godoc
// @Summary Reject booking
// @Description Reject an existing booking (requires authentication)
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Booking ID"
// @Param booking body models.Booking true "Reject booking data"
// @Success 200 {object} models.ApiResponse{data=models.Booking} "Booking approved"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 404 {object} models.ApiResponse "Booking not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings/{id}/reject [patch]
func RejectBooking(c* gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid booking ID"})
		return
	}

	// Get userID from JWT context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  false,
			"message": "User not authenticated",
		})
		return
	}
	
	updatedBooking, err := bookingRepo.Reject(id, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to reject booking",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Booking rejected successfully",
		"data":    updatedBooking,
	})
}

// DeleteBooking godoc
// @Summary Delete booking
// @Description Delete a booking (requires authentication)
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param id path int true "Booking ID"
// @Success 200 {object} models.ApiResponse "Booking deleted"
// @Failure 400 {object} models.ApiResponse "Invalid ID"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 404 {object} models.ApiResponse "Booking not found"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /bookings/{id} [delete]
func DeleteBooking(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid booking ID"})
		return
	}

	success, err := bookingRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to delete booking",
		})
		return
	}

	if !success {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  false,
			"message": "Booking not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Booking deleted successfully",
	})
}
