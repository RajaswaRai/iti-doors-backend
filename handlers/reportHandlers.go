package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"rajaswa/iti-doors/models"

	"github.com/gin-gonic/gin"
)

// GenerateMonthlyReport godoc
// @Summary Generate monthly room usage report
// @Description Generate a monthly report of room bookings and usage statistics
// @Tags Reports
// @Produce json
// @Security BearerAuth
// @Param year query int true "Year"
// @Param month query int true "Month (1-12)"
// @Success 200 {object} models.ApiResponse{data=models.MonthlyReport} "Monthly report"
// @Failure 400 {object} models.ApiResponse "Invalid parameters"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /reports/monthly [get]
func GenerateMonthlyReport(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	if yearStr == "" || monthStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Year and month parameters are required",
		})
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid year parameter",
		})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid month parameter (must be 1-12)",
		})
		return
	}

	// Get all bookings for the month
	bookings, err := bookingRepo.GetBookingsByMonth(year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch bookings",
		})
		return
	}

	// Get all rooms for summary calculation
	rooms, err := roomRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch rooms",
		})
		return
	}

	// Calculate room usage summary
	summary := calculateRoomUsageSummary(bookings, rooms, year, month)

	report := models.MonthlyReport{
		Month:    time.Month(month).String(),
		Year:     year,
		Bookings: bookings,
		Summary:  summary,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   report,
	})
}

// ExportMonthlyReportJSON godoc
// @Summary Export monthly report as JSON
// @Description Export monthly room usage report to JSON file
// @Tags Reports
// @Produce json
// @Security BearerAuth
// @Param year query int true "Year"
// @Param month query int true "Month (1-12)"
// @Success 200 {object} models.ApiResponse "Export successful"
// @Failure 400 {object} models.ApiResponse "Invalid parameters"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /reports/monthly/export/json [get]
func ExportMonthlyReportJSON(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	if yearStr == "" || monthStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Year and month parameters are required",
		})
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid year parameter",
		})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid month parameter (must be 1-12)",
		})
		return
	}

	// Get all bookings for the month
	bookings, err := bookingRepo.GetBookingsByMonth(year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch bookings",
		})
		return
	}

	// Get all rooms for summary calculation
	rooms, err := roomRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch rooms",
		})
		return
	}

	// Calculate room usage summary
	summary := calculateRoomUsageSummary(bookings, rooms, year, month)

	report := models.MonthlyReport{
		Month:    time.Month(month).String(),
		Year:     year,
		Bookings: bookings,
		Summary:  summary,
	}

	// Create filename
	filename := fmt.Sprintf("monthly_report_%04d_%02d.json", year, month)
	filepath := fmt.Sprintf("./reports/%s", filename)

	// Create reports directory if it doesn't exist
	if err := os.MkdirAll("./reports", 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to create reports directory",
		})
		return
	}

	// Write JSON file
	file, err := os.Create(filepath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to create report file",
		})
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to write report file",
		})
		return
	}

	c.Header("Content-Description", "File Transfer")
    c.Header("Content-Transfer-Encoding", "binary")
    c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
    c.Header("Content-Type", "application/json")

    // Mengirim file langsung ke client
    c.File(filepath)
}

// ExportMonthlyReportCSV godoc
// @Summary Export monthly report summary as CSV
// @Description Export monthly room usage summary to CSV file
// @Tags Reports
// @Produce json
// @Security BearerAuth
// @Param year query int true "Year"
// @Param month query int true "Month (1-12)"
// @Success 200 {object} models.ApiResponse "Export successful"
// @Failure 400 {object} models.ApiResponse "Invalid parameters"
// @Failure 401 {object} models.ApiResponse "Unauthorized"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /reports/monthly/export/csv [get]
func ExportMonthlyReportCSV(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	if yearStr == "" || monthStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Year and month parameters are required",
		})
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid year parameter",
		})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid month parameter (must be 1-12)",
		})
		return
	}

	// Get all bookings for the month
	bookings, err := bookingRepo.GetBookingsByMonth(year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch bookings",
		})
		return
	}

	// Get all rooms for summary calculation
	rooms, err := roomRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to fetch rooms",
		})
		return
	}

	// Calculate room usage summary
	summary := calculateRoomUsageSummary(bookings, rooms, year, month)

	// Set header untuk download CSV
    filename := fmt.Sprintf("monthly_summary_%04d_%02d.csv", year, month)
    c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
    c.Header("Content-Type", "text/csv")

    writer := csv.NewWriter(c.Writer) // Menulis langsung ke response body
    defer writer.Flush()

    // Write header
    writer.Write([]string{"Room Name", "Total Hours", "Total Bookings"})

    // Write data
    for _, item := range summary {
        writer.Write([]string{
            item.RoomName,
            fmt.Sprintf("%.2f", item.TotalHours),
            fmt.Sprintf("%d", item.TotalBookings),
        })
    }
}

// calculateRoomUsageSummary calculates room usage statistics for a given month
func calculateRoomUsageSummary(bookings []models.Booking, rooms []models.Room, year, month int) []models.RoomUsageSummary {
	roomStats := make(map[string]*models.RoomUsageSummary)

	// Initialize all rooms with zero stats
	for _, room := range rooms {
		roomStats[room.RoomName] = &models.RoomUsageSummary{
			RoomName:      room.RoomName,
			TotalHours:    0,
			TotalBookings: 0,
		}
	}

	// Calculate stats from bookings
	for _, booking := range bookings {
		if stat, exists := roomStats[booking.RoomName]; exists {
			stat.TotalBookings++

			// Calculate hours from booking duration
			checkIn, err := time.Parse("2006-01-02 15:04:05", booking.CheckIn)
			if err != nil {
				continue
			}
			checkOut, err := time.Parse("2006-01-02 15:04:05", booking.CheckOut)
			if err != nil {
				continue
			}

			duration := checkOut.Sub(checkIn)
			stat.TotalHours += duration.Hours()
		}
	}

	// Convert map to slice
	var summary []models.RoomUsageSummary
	for _, stat := range roomStats {
		summary = append(summary, *stat)
	}

	return summary
}