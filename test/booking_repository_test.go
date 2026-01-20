package test

import (
	"testing"

	"rajaswa/iti-doors/models"
	"rajaswa/iti-doors/repository"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestNewBookingRepository(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewBookingRepository(db)
	assert.NotNil(t, repo)
}

func TestBookingRepository_GetAll(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewBookingRepository(db)

	rows := sqlmock.NewRows([]string{"id", "booking_code", "username", "room_name", "check_in", "check_out", "status", "total_price", "booking_date"}).
		AddRow(1, "BK-001", "user1", "Room A", "2024-01-01", "2024-01-02", "confirmed", 100000, "2023-12-31").
		AddRow(2, "BK-002", "user2", "Room B", "2024-01-03", "2024-01-04", "pending", 200000, "2023-12-31")

	// Match broadly to avoid whitespace issues
	mock.ExpectQuery(`SELECT\s+b.id,.*FROM bookings b.*JOIN users u.*JOIN rooms r.*ORDER BY b.id`).WillReturnRows(rows)

	bookings, err := repo.GetAll()
	assert.NoError(t, err)
	assert.Len(t, bookings, 2)
	assert.Equal(t, "BK-001", bookings[0].BookingCode)
	assert.Equal(t, "user1", bookings[0].UserName)
}

func TestBookingRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewBookingRepository(db)

	rows := sqlmock.NewRows([]string{"id", "booking_code", "username", "room_name", "check_in", "check_out", "status", "total_price", "booking_date"}).
		AddRow(1, "BK-001", "user1", "Room A", "2024-01-01", "2024-01-02", "confirmed", 100000, "2023-12-31")

	mock.ExpectQuery(`SELECT\s+b.id,.*FROM bookings b.*WHERE b.id = \?`).WithArgs(1).WillReturnRows(rows)

	booking, err := repo.GetByID(1)
	assert.NoError(t, err)
	assert.NotNil(t, booking)
	assert.Equal(t, 1, booking.ID)
}

func TestBookingRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewBookingRepository(db)

	booking := &models.Booking{
		BookingCode: "BK-NEW",
		CheckIn:     "2024-02-01",
		CheckOut:    "2024-02-02",
		Status:      "pending",
		TotalPrice:  150000,
		BookingDate: "2024-01-25",
	}
	userID := 1
	roomID := 2

	mock.ExpectExec(`INSERT INTO bookings`).
		WithArgs(booking.BookingCode, userID, roomID, booking.CheckIn, booking.CheckOut, booking.Status, booking.TotalPrice, booking.BookingDate).
		WillReturnResult(sqlmock.NewResult(1, 1))

	createdBooking, err := repo.Create(booking, userID, roomID)
	assert.NoError(t, err)
	assert.NotNil(t, createdBooking)
	assert.Equal(t, 1, createdBooking.ID)
}

func TestBookingRepository_CheckConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewBookingRepository(db)

	roomID := 1
	checkIn := "2024-01-01 10:00:00"
	checkOut := "2024-01-01 12:00:00"

	// Case 1: Conflict exists
	rows := sqlmock.NewRows([]string{"count"}).AddRow(1)
	
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM bookings`).
		WithArgs(roomID, checkIn, checkIn, checkOut, checkOut, checkIn, checkOut).
		WillReturnRows(rows)

	conflict, err := repo.CheckConflict(roomID, checkIn, checkOut)
	assert.NoError(t, err)
	assert.True(t, conflict)

	// Case 2: No conflict
	rows2 := sqlmock.NewRows([]string{"count"}).AddRow(0)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM bookings`).
		WithArgs(roomID, checkIn, checkIn, checkOut, checkOut, checkIn, checkOut).
		WillReturnRows(rows2)

	conflict, err = repo.CheckConflict(roomID, checkIn, checkOut)
	assert.NoError(t, err)
	assert.False(t, conflict)
}

func TestBookingRepository_GetBookingsByMonth(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewBookingRepository(db)

	year := 2024
	month := 1

	rows := sqlmock.NewRows([]string{"id", "booking_code", "username", "room_name", "check_in", "check_out", "status", "total_price", "booking_date"}).
		AddRow(1, "BK-001", "user1", "Room A", "2024-01-01", "2024-01-02", "confirmed", 100000, "2023-12-31")

	mock.ExpectQuery(`SELECT\s+b.id,.*FROM bookings b.*WHERE strftime\('%Y', b.check_in\)`).
		WithArgs(year, month).
		WillReturnRows(rows)

	bookings, err := repo.GetBookingsByMonth(year, month)
	assert.NoError(t, err)
	assert.Len(t, bookings, 1)
}