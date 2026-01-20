package repository

import (
	"database/sql"
	"rajaswa/iti-doors/models"
)

// BookingRepository handles booking database operations
type BookingRepository struct {
	db *sql.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

// GetAll retrieves all bookings with user and room names
func (br *BookingRepository) GetAll() ([]models.Booking, error) {
	rows, err := br.db.Query(`
		SELECT 
			b.id, b.booking_code, u.username, r.room_name, 
			b.check_in, b.check_out, b.status, b.total_price, b.booking_date
		FROM bookings b
		JOIN users u ON b.user_id = u.id
		JOIN rooms r ON b.room_id = r.id
		ORDER BY b.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var booking models.Booking
		err := rows.Scan(&booking.ID, &booking.BookingCode, &booking.UserName, &booking.RoomName, &booking.CheckIn, &booking.CheckOut, &booking.Status, &booking.TotalPrice, &booking.BookingDate)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

// GetByID retrieves a booking by ID with user and room names
func (br *BookingRepository) GetByID(id int) (*models.Booking, error) {
	var booking models.Booking
	err := br.db.QueryRow(`
		SELECT 
			b.id, b.booking_code, u.username, r.room_name, 
			b.check_in, b.check_out, b.status, b.total_price, b.booking_date
		FROM bookings b
		JOIN users u ON b.user_id = u.id
		JOIN rooms r ON b.room_id = r.id
		WHERE b.id = ?
	`, id).Scan(&booking.ID, &booking.BookingCode, &booking.UserName, &booking.RoomName, &booking.CheckIn, &booking.CheckOut, &booking.Status, &booking.TotalPrice, &booking.BookingDate)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &booking, nil
}

// Create inserts a new booking
func (br *BookingRepository) Create(booking *models.Booking, userID int, roomID int) (*models.Booking, error) {
	result, err := br.db.Exec(
		"INSERT INTO bookings (booking_code, user_id, room_id, check_in, check_out, status, total_price, booking_date) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		booking.BookingCode, userID, roomID, booking.CheckIn, booking.CheckOut, booking.Status, booking.TotalPrice, booking.BookingDate,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	booking.ID = int(id)
	return booking, nil
}

// Update modifies an existing booking
func (br *BookingRepository) Update(id int, booking *models.Booking, userID int, roomID int) (*models.Booking, error) {
	_, err := br.db.Exec(
		"UPDATE bookings SET booking_code = ?, user_id = ?, room_id = ?, check_in = ?, check_out = ?, status = ?, total_price = ?, booking_date = ? WHERE id = ?",
		booking.BookingCode, userID, roomID, booking.CheckIn, booking.CheckOut, booking.Status, booking.TotalPrice, booking.BookingDate, id,
	)
	if err != nil {
		return nil, err
	}

	booking.ID = id
	return booking, nil
}

// Approve an existing booking
func (br *BookingRepository) Approve(id int, userID int) (*models.Booking, error) {
	_, err := br.db.Exec(
		"UPDATE bookings SET status = ? WHERE id = ?",
		"confirmed", id,
	)
	if err != nil {
		return nil, err
	}

	// Return the updated booking
	return br.GetByID(id)
}

// Reject an existing booking
func (br *BookingRepository) Reject(id int, userID int) (*models.Booking, error) {
	_, err := br.db.Exec(
		"UPDATE bookings SET status = ? WHERE id = ?",
		"cancelled", id,
	)
	if err != nil {
		return nil, err
	}

	// Return the updated booking
	return br.GetByID(id)
}

// CheckConflict checks if a new booking conflicts with existing bookings
func (br *BookingRepository) CheckConflict(roomID int, checkIn, checkOut string, excludeBookingID ...int) (bool, error) {
	query := `
		SELECT COUNT(*) FROM bookings
		WHERE room_id = ?
		AND status IN ('pending', 'confirmed')
		AND (
			(check_in <= ? AND check_out > ?) OR
			(check_in < ? AND check_out >= ?) OR
			(check_in >= ? AND check_out <= ?)
		)
	`

	args := []interface{}{roomID, checkIn, checkIn, checkOut, checkOut, checkIn, checkOut}

	// Exclude specific booking ID if provided (for updates)
	if len(excludeBookingID) > 0 {
		query += " AND id != ?"
		args = append(args, excludeBookingID[0])
	}

	var count int
	err := br.db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// GetBookingsByMonth retrieves bookings for a specific month
func (br *BookingRepository) GetBookingsByMonth(year, month int) ([]models.Booking, error) {
	query := `
		SELECT
			b.id, b.booking_code, u.username, r.room_name,
			b.check_in, b.check_out, b.status, b.total_price, b.booking_date
		FROM bookings b
		JOIN users u ON b.user_id = u.id
		JOIN rooms r ON b.room_id = r.id
		WHERE strftime('%Y', b.check_in) = printf('%04d', ?)
		AND strftime('%m', b.check_in) = printf('%02d', ?)
		ORDER BY b.check_in
	`

	rows, err := br.db.Query(query, year, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var booking models.Booking
		err := rows.Scan(&booking.ID, &booking.BookingCode, &booking.UserName, &booking.RoomName,
			&booking.CheckIn, &booking.CheckOut, &booking.Status, &booking.TotalPrice, &booking.BookingDate)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

// Delete removes a booking
func (br *BookingRepository) Delete(id int) (bool, error) {
	result, err := br.db.Exec("DELETE FROM bookings WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

// GetCount returns the total number of bookings
func (br *BookingRepository) GetCount() (int, error) {
	var count int
	err := br.db.QueryRow("SELECT COUNT(*) FROM bookings").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// GetCountByStatus returns the number of bookings by status
func (br *BookingRepository) GetCountByStatus(status string) (int, error) {
	var count int
	err := br.db.QueryRow("SELECT COUNT(*) FROM bookings WHERE status = ?", status).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// GetRecent retrieves the most recent bookings (limited by limit)
func (br *BookingRepository) GetRecent(limit int) ([]models.Booking, error) {
	rows, err := br.db.Query(`
		SELECT
			b.id, b.booking_code, u.username, r.room_name,
			b.check_in, b.check_out, b.status, b.total_price, b.booking_date
		FROM bookings b
		JOIN users u ON b.user_id = u.id
		JOIN rooms r ON b.room_id = r.id
		ORDER BY b.booking_date DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var booking models.Booking
		err := rows.Scan(&booking.ID, &booking.BookingCode, &booking.UserName, &booking.RoomName,
			&booking.CheckIn, &booking.CheckOut, &booking.Status, &booking.TotalPrice, &booking.BookingDate)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}