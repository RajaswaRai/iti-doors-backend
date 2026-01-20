package database

import (
	"database/sql"
	"log"
)

// SeedDatabase populates the database with initial data
func SeedDatabase(db *sql.DB) error {
	// Check if data already exists
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return err
	}

	// If data already exists, skip seeding
	if count > 0 {
		log.Println("Database already seeded, skipping...")
		return nil
	}

	log.Println("Starting database seeding...")

	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	// Insert Users
	users := []map[string]interface{}{
		{
			"username":  "admin1",
			"email":     "admin1@itidoorz.com",
			"password":  "password123",
			"role":      "admin",
			"status":    "active",
			"join_date": "2024-01-15",
		},
		{
			"username":  "john_doe",
			"email":     "john@example.com",
			"password":  "password456",
			"role":      "user",
			"status":    "active",
			"join_date": "2024-02-20",
		},
		{
			"username":  "jane_smith",
			"email":     "jane@example.com",
			"password":  "password789",
			"role":      "user",
			"status":    "active",
			"join_date": "2024-03-10",
		},
		{
			"username":  "admin2",
			"email":     "admin2@itidoorz.com",
			"password":  "adminpass123",
			"role":      "admin",
			"status":    "active",
			"join_date": "2024-01-20",
		},
		{
			"username":  "bob_wilson",
			"email":     "bob@example.com",
			"password":  "bobpass123",
			"role":      "user",
			"status":    "inactive",
			"join_date": "2024-04-05",
		},
		{
			"username":  "alice_johnson",
			"email":     "alice@example.com",
			"password":  "alicepass123",
			"role":      "user",
			"status":    "active",
			"join_date": "2024-05-12",
		},
	}

	userInsertStmt, err := tx.Prepare(`
		INSERT INTO users (username, email, password, role, status, join_date)
		VALUES (?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer userInsertStmt.Close()

	userMap := make(map[string]int64) // Store username -> id mapping

	for _, user := range users {
		result, err := userInsertStmt.Exec(
			user["username"],
			user["email"],
			user["password"],
			user["role"],
			user["status"],
			user["join_date"],
		)
		if err != nil {
			tx.Rollback()
			return err
		}
		id, _ := result.LastInsertId()
		userMap[user["username"].(string)] = id
		log.Printf("✓ User inserted: %s (ID: %d)\n", user["username"], id)
	}

	// Insert Rooms
	rooms := []map[string]interface{}{
		{
			"room_name":     "Meeting Room A",
			"type":          "Small Meeting",
			"capacity":      8,
			"price_per_day": 500000,
			"status":        "available",
			"amenities":     "Projector, Whiteboard, AC",
			"description":   "Ruang meeting kecil dengan fasilitas standar",
			"created_date":  "2024-01-10",
		},
		{
			"room_name":     "Conference Room B",
			"type":          "Large Conference",
			"capacity":      20,
			"price_per_day": 1000000,
			"status":        "available",
			"amenities":     "Video Conference, Smart Board, WiFi",
			"description":   "Ruang konferensi besar dengan fasilitas modern",
			"created_date":  "2024-01-15",
		},
		{
			"room_name":     "Event Space C",
			"type":          "Ballroom",
			"capacity":      100,
			"price_per_day": 2000000,
			"status":        "available",
			"amenities":     "Sound System, Lighting, Catering Area",
			"description":   "Ruang event besar dengan kapasitas hingga 100 orang",
			"created_date":  "2024-01-20",
		},
		{
			"room_name":     "Training Room D",
			"type":          "Training",
			"capacity":      30,
			"price_per_day": 750000,
			"status":        "maintenance",
			"amenities":     "Projector, Training Tables, AC",
			"description":   "Ruang pelatihan dengan setup flexible",
			"created_date":  "2024-02-01",
		},
		{
			"room_name":     "Executive Lounge E",
			"type":          "VIP Room",
			"capacity":      12,
			"price_per_day": 1500000,
			"status":        "available",
			"amenities":     "Premium Furniture, Espresso Machine, WiFi",
			"description":   "Ruang eksklusif untuk klien VIP",
			"created_date":  "2024-02-05",
		},
		{
			"room_name":     "Board Room F",
			"type":          "Boardroom",
			"capacity":      15,
			"price_per_day": 800000,
			"status":        "available",
			"amenities":     "Smart Board, Video Conference, Catering",
			"description":   "Ruang board dengan teknologi terkini",
			"created_date":  "2024-02-10",
		},
	}

	roomInsertStmt, err := tx.Prepare(`
		INSERT INTO rooms (room_name, type, capacity, price_per_day, status, amenities, description, created_date)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer roomInsertStmt.Close()

	roomMap := make(map[string]int64) // Store room_name -> id mapping

	for _, room := range rooms {
		result, err := roomInsertStmt.Exec(
			room["room_name"],
			room["type"],
			room["capacity"],
			room["price_per_day"],
			room["status"],
			room["amenities"],
			room["description"],
			room["created_date"],
		)
		if err != nil {
			tx.Rollback()
			return err
		}
		id, _ := result.LastInsertId()
		roomMap[room["room_name"].(string)] = id
		log.Printf("✓ Room inserted: %s (ID: %d)\n", room["room_name"], id)
	}

	// Insert Bookings
		
	bookings := []map[string]interface{}{
		{
			"booking_code": "BK-001-2024",
			"user_id":      userMap["john_doe"],
			"room_id":      roomMap["Meeting Room A"],
			"check_in":     "2024-01-20 09:00:00",
			"check_out":    "2024-01-20 12:00:00", // 3 Jam
			"status":       "completed",
			"total_price":  500000,
			"booking_date": "2024-01-15",
		},
		{
			"booking_code": "BK-002-2024",
			"user_id":      userMap["jane_smith"],
			"room_id":      roomMap["Conference Room B"],
			"check_in":     "2024-02-10 13:00:00",
			"check_out":    "2024-02-10 17:00:00", // 4 Jam
			"status":       "confirmed",
			"total_price":  1000000,
			"booking_date": "2024-02-01",
		},
		{
			"booking_code": "BK-003-2024",
			"user_id":      userMap["bob_wilson"],
			"room_id":      roomMap["Event Space C"],
			"check_in":     "2024-02-15 08:00:00",
			"check_out":    "2024-02-15 18:00:00", // 10 Jam
			"status":       "pending",
			"total_price":  2000000,
			"booking_date": "2024-02-05",
		},
		{
			"booking_code": "BK-004-2024",
			"user_id":      userMap["alice_johnson"],
			"room_id":      roomMap["Meeting Room A"],
			"check_in":     "2024-03-01 10:00:00",
			"check_out":    "2024-03-01 15:30:00", // 5.5 Jam
			"status":       "confirmed",
			"total_price":  500000,
			"booking_date": "2024-02-20",
		},
		{
			"booking_code": "BK-005-2024",
			"user_id":      userMap["john_doe"],
			"room_id":      roomMap["Training Room D"],
			"check_in":     "2024-01-25 09:00:00",
			"check_out":    "2024-01-25 17:00:00", // 8 Jam
			"status":       "cancelled",
			"total_price":  750000,
			"booking_date": "2024-01-10",
		},
		{
			"booking_code": "BK-006-2024",
			"user_id":      userMap["jane_smith"],
			"room_id":      roomMap["Conference Room B"],
			"check_in":     "2024-03-10 08:00:00",
			"check_out":    "2024-03-10 12:00:00", // 4 Jam
			"status":       "pending",
			"total_price":  2000000,
			"booking_date": "2024-03-01",
		},
	}

	bookingInsertStmt, err := tx.Prepare(`
		INSERT INTO bookings (booking_code, user_id, room_id, check_in, check_out, status, total_price, booking_date)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer bookingInsertStmt.Close()

	for _, booking := range bookings {
		_, err := bookingInsertStmt.Exec(
			booking["booking_code"],
			booking["user_id"],
			booking["room_id"],
			booking["check_in"],
			booking["check_out"],
			booking["status"],
			booking["total_price"],
			booking["booking_date"],
		)
		if err != nil {
			tx.Rollback()
			return err
		}
		log.Printf("✓ Booking inserted: %s\n", booking["booking_code"])
	}

	// Commit transaction
	err = tx.Commit()
	if err != nil {
		return err
	}

	log.Println("✓ Database seeding completed successfully!")
	return nil
}
