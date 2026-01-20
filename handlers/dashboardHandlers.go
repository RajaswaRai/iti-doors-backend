package handlers

import (
	"net/http"

	"rajaswa/iti-doors/models"

	"github.com/gin-gonic/gin"
)

// DashboardStats represents the dashboard statistics
type DashboardStats struct {
	TotalUsers       int `json:"totalUsers"`
	TotalRooms       int `json:"totalRooms"`
	TotalBookings    int `json:"totalBookings"`
	ActiveBookings   int `json:"activeBookings"`
	MaintenanceRooms int `json:"maintenanceRooms"`
}

// DashboardData represents the complete dashboard data
type DashboardData struct {
	Stats         DashboardStats     `json:"stats"`
	RecentBookings []models.Booking  `json:"recentBookings"`
	RecentUsers    []models.User     `json:"recentUsers"`
	RoomStatus     []models.Room     `json:"roomStatus"`
}

// GetDashboardData godoc
// @Summary Get dashboard data
// @Description Retrieve dashboard statistics and recent data
// @Tags Dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ApiResponse{data=DashboardData} "Dashboard data"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /dashboard [get]
func GetDashboardData(c *gin.Context) {
	// Get stats
	totalUsers, err := userRepo.GetCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch user count",
		})
		return
	}

	totalRooms, err := roomRepo.GetCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch room count",
		})
		return
	}

	totalBookings, err := bookingRepo.GetCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch booking count",
		})
		return
	}

	activeBookings, err := bookingRepo.GetCountByStatus("confirmed")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch active booking count",
		})
		return
	}

	maintenanceRooms, err := roomRepo.GetCountByStatus("maintenance")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch maintenance room count",
		})
		return
	}

	stats := DashboardStats{
		TotalUsers:       totalUsers,
		TotalRooms:       totalRooms,
		TotalBookings:    totalBookings,
		ActiveBookings:   activeBookings,
		MaintenanceRooms: maintenanceRooms,
	}

	// Get recent data
	recentBookings, err := bookingRepo.GetRecent(5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch recent bookings",
		})
		return
	}

	recentUsers, err := userRepo.GetRecent(5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch recent users",
		})
		return
	}

	roomStatus, err := roomRepo.GetRecent(5)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch room status",
		})
		return
	}

	dashboardData := DashboardData{
		Stats:         stats,
		RecentBookings: recentBookings,
		RecentUsers:    recentUsers,
		RoomStatus:     roomStatus,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   dashboardData,
	})
}
