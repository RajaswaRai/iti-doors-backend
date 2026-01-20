package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role"` // admin, dosen, user
	Status   string `json:"status"` // pending, active, inactive
	JoinDate string `json:"joinDate"`
}

// Room represents a room
type Room struct {
	ID           int    `json:"id"`
	RoomName     string `json:"roomName"`
	Type         string `json:"type"`
	Capacity     int    `json:"capacity"`
	PricePerDay  int    `json:"pricePerDay"`
	Status       string `json:"status"`
	Amenities    string `json:"amenities"`
	Description  string `json:"description"`
	CreatedDate  string `json:"createdDate"`
}

// Booking represents a booking
type Booking struct {
	ID          int    `json:"id"`
	BookingCode string `json:"bookingCode"`
	UserName    string `json:"userName"`
	RoomName    string `json:"roomName"`
	CheckIn     string `json:"checkIn"`
	CheckOut    string `json:"checkOut"`
	Status      string `json:"status"`
	TotalPrice  int    `json:"totalPrice"`
	BookingDate string `json:"bookingDate"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents login response with token
type LoginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	User    *User  `json:"user"`
}

// Response represents a generic API response
type Response struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ApiResponse represents API response format
type ApiResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// MonthlyReport represents a monthly room usage report
type MonthlyReport struct {
	Month     string            `json:"month"`
	Year      int               `json:"year"`
	Bookings  []Booking         `json:"bookings"`
	Summary   []RoomUsageSummary `json:"summary"`
}

// RoomUsageSummary represents room usage summary for a month
type RoomUsageSummary struct {
	RoomName    string  `json:"roomName"`
	TotalHours  float64 `json:"totalHours"`
	TotalBookings int   `json:"totalBookings"`
}

// GetCurrentDateTime returns current date and time in RFC3339 format
func GetCurrentDateTime() string {
	return time.Now().Format(time.RFC3339)
}
