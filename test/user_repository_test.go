package test

import (
	"testing"

	"rajaswa/iti-doors/models"
	"rajaswa/iti-doors/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestUserRepository_GetAll(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewUserRepository(db)

	rows := sqlmock.NewRows([]string{"id", "username", "email", "password", "role", "status", "join_date"}).
		AddRow(1, "admin", "admin@example.com", "pass", "admin", "active", "2024-01-01")

	mock.ExpectQuery(`SELECT id, username, email, password, role, status, join_date FROM users ORDER BY id`).WillReturnRows(rows)

	users, err := repo.GetAll()
	assert.NoError(t, err)
	assert.Len(t, users, 1)
	assert.Equal(t, "admin", users[0].Username)
}

func TestUserRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewUserRepository(db)

	user := &models.User{
		Username: "newuser",
		Email:    "new@example.com",
		Password: "password",
		Role:     "user",
		Status:   "active",
		JoinDate: "2024-01-01",
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(user.Username, user.Email, user.Password, user.Role, user.Status, user.JoinDate).
		WillReturnResult(sqlmock.NewResult(1, 1))

	createdUser, err := repo.Create(user)
	assert.NoError(t, err)
	assert.Equal(t, 1, createdUser.ID)
}