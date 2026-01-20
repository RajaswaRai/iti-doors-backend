package repository

import (
	"database/sql"
	"rajaswa/iti-doors/models"
)

// UserRepository handles user database operations
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetAll retrieves all users
func (ur *UserRepository) GetAll() ([]models.User, error) {
	rows, err := ur.db.Query("SELECT id, username, email, password, role, status, join_date FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Role, &user.Status, &user.JoinDate)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// GetByID retrieves a user by ID
func (ur *UserRepository) GetByID(id int) (*models.User, error) {
	var user models.User
	err := ur.db.QueryRow("SELECT id, username, email, password, role, status, join_date FROM users WHERE id = ?", id).
		Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Role, &user.Status, &user.JoinDate)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

// Create inserts a new user
func (ur *UserRepository) Create(user *models.User) (*models.User, error) {
	result, err := ur.db.Exec(
		"INSERT INTO users (username, email, password, role, status, join_date) VALUES (?, ?, ?, ?, ?, ?)",
		user.Username, user.Email, user.Password, user.Role, user.Status, user.JoinDate,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	user.ID = int(id)
	return user, nil
}

// Update modifies an existing user
func (ur *UserRepository) Update(id int, user *models.User) (*models.User, error) {
	_, err := ur.db.Exec(
		"UPDATE users SET username = ?, email = ?, role = ?, status = ? WHERE id = ?",
		user.Username, user.Email, user.Role, user.Status, id,
	)
	if err != nil {
		return nil, err
	}

	user.ID = id
	return user, nil
}

// Delete removes a user
func (ur *UserRepository) Delete(id int) (bool, error) {
	// Check if user has bookings
	var count int
	err := ur.db.QueryRow("SELECT COUNT(*) FROM bookings WHERE user_id = ?", id).Scan(&count)
	if err != nil {
		return false, err
	}

	if count > 0 {
		return false, nil // User has bookings, cannot delete
	}

	result, err := ur.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

// GetCount returns the total number of users
func (ur *UserRepository) GetCount() (int, error) {
	var count int
	err := ur.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// GetRecent retrieves the most recent users (limited by limit)
func (ur *UserRepository) GetRecent(limit int) ([]models.User, error) {
	rows, err := ur.db.Query("SELECT id, username, email, password, role, status, join_date FROM users ORDER BY join_date DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Role, &user.Status, &user.JoinDate)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
