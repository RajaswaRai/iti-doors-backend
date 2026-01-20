package repository

import (
	"database/sql"
	"rajaswa/iti-doors/models"
)

// RoomRepository handles room database operations
type RoomRepository struct {
	db *sql.DB
}

// NewRoomRepository creates a new room repository
func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

// GetAll retrieves all rooms
func (rr *RoomRepository) GetAll() ([]models.Room, error) {
	rows, err := rr.db.Query("SELECT id, room_name, type, capacity, price_per_day, status, amenities, description, created_date FROM rooms ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var room models.Room
		err := rows.Scan(&room.ID, &room.RoomName, &room.Type, &room.Capacity, &room.PricePerDay, &room.Status, &room.Amenities, &room.Description, &room.CreatedDate)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}

// GetByID retrieves a room by ID
func (rr *RoomRepository) GetByID(id int) (*models.Room, error) {
	var room models.Room
	err := rr.db.QueryRow("SELECT id, room_name, type, capacity, price_per_day, status, amenities, description, created_date FROM rooms WHERE id = ?", id).
		Scan(&room.ID, &room.RoomName, &room.Type, &room.Capacity, &room.PricePerDay, &room.Status, &room.Amenities, &room.Description, &room.CreatedDate)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &room, nil
}

// Create inserts a new room
func (rr *RoomRepository) Create(room *models.Room) (*models.Room, error) {
	result, err := rr.db.Exec(
		"INSERT INTO rooms (room_name, type, capacity, price_per_day, status, amenities, description, created_date) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		room.RoomName, room.Type, room.Capacity, room.PricePerDay, room.Status, room.Amenities, room.Description, room.CreatedDate,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	room.ID = int(id)
	return room, nil
}

// Update modifies an existing room
func (rr *RoomRepository) Update(id int, room *models.Room) (*models.Room, error) {
	_, err := rr.db.Exec(
		"UPDATE rooms SET room_name = ?, type = ?, capacity = ?, price_per_day = ?, status = ?, amenities = ?, description = ?, created_date = ? WHERE id = ?",
		room.RoomName, room.Type, room.Capacity, room.PricePerDay, room.Status, room.Amenities, room.Description, room.CreatedDate, id,
	)
	if err != nil {
		return nil, err
	}

	room.ID = id
	return room, nil
}

// Delete removes a room
func (rr *RoomRepository) Delete(id int) (bool, error) {
	// Check if room has bookings
	var count int
	err := rr.db.QueryRow("SELECT COUNT(*) FROM bookings WHERE room_id = ?", id).Scan(&count)
	if err != nil {
		return false, err
	}

	if count > 0 {
		return false, nil // Room has bookings, cannot delete
	}

	result, err := rr.db.Exec("DELETE FROM rooms WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

// GetCount returns the total number of rooms
func (rr *RoomRepository) GetCount() (int, error) {
	var count int
	err := rr.db.QueryRow("SELECT COUNT(*) FROM rooms").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// GetCountByStatus returns the number of rooms by status
func (rr *RoomRepository) GetCountByStatus(status string) (int, error) {
	var count int
	err := rr.db.QueryRow("SELECT COUNT(*) FROM rooms WHERE status = ?", status).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// GetRecent retrieves the most recent rooms (limited by limit)
func (rr *RoomRepository) GetRecent(limit int) ([]models.Room, error) {
	rows, err := rr.db.Query("SELECT id, room_name, type, capacity, price_per_day, status, amenities, description, created_date FROM rooms ORDER BY created_date DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var room models.Room
		err := rows.Scan(&room.ID, &room.RoomName, &room.Type, &room.Capacity, &room.PricePerDay, &room.Status, &room.Amenities, &room.Description, &room.CreatedDate)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}
