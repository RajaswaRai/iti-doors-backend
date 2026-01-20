package handlers

import (
	"net/http"

	"rajaswa/iti-doors/models"
	utils "rajaswa/iti-doors/services"

	"github.com/gin-gonic/gin"
)

// Login godoc
// @Summary User login
// @Description Authenticate user with username and password to get JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param login body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.ApiResponse{data=models.LoginResponse} "Login successful"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 401 {object} models.ApiResponse "Invalid credentials"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var loginReq models.LoginRequest
	if err := c.BindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Invalid request body"})
		return
	}

	// Simple authentication check (in production, use JWT and database)
	if loginReq.Username == "" || loginReq.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Username and password required"})
		return
	}

	// Get all users from database
	users, err := userRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Database error"})
		return
	}

	// Find user by username
	var user *models.User
	for i := range users {
		if users[i].Username == loginReq.Username {
			user = &users[i]
			break
		}
	}

	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid username or password"})
		return
	}

	// In production, hash and compare passwords
	if user.Password != loginReq.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid username or password"})
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Login successful",
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":       user.ID,
				"username": user.Username,
				"email":    user.Email,
				"role":     user.Role,
			},
		},
	})
}


// Register godoc
// @Summary User registration
// @Description Register a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param register body models.RegisterRequest true "Registration data"
// @Success 201 {object} models.ApiResponse{data=models.User} "Registration successful"
// @Failure 400 {object} models.ApiResponse "Invalid request"
// @Failure 409 {object} models.ApiResponse "Username or email already exists"
// @Failure 500 {object} models.ApiResponse "Server error"
// @Router /auth/register [post]
func Register(c *gin.Context) {
	var regReq struct {
		Username string `json:"username" binding:"required"`
		Fullname string `json:"fullname" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.BindJSON(&regReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Invalid request body",
		})
		return
	}

	// Get all users to check if username or email exists
	users, err := userRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Database error",
		})
		return
	}

	for _, user := range users {
		if user.Username == regReq.Username {
			c.JSON(http.StatusConflict, gin.H{
				"status":  false,
				"message": "Username already exists",
			})
			return
		}
		if user.Email == regReq.Email {
			c.JSON(http.StatusConflict, gin.H{
				"status":  false,
				"message": "Email already exists",
			})
			return
		}
	}

	// Create new user
	newUser := models.User{
		Username: regReq.Username,
		Email:    regReq.Email,
		Password: regReq.Password, // In production, hash the password
		Role:     "user",
		Status:   "active",
		JoinDate: models.GetCurrentDateTime(),
	}

	createdUser, err := userRepo.Create(&newUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to create user",
		})
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(createdUser.ID, createdUser.Username, createdUser.Email, createdUser.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  true,
		"message": "Registration successful",
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":       createdUser.ID,
				"username": createdUser.Username,
				"email":    createdUser.Email,
				"role":     createdUser.Role,
			},
		},
	})
}

// Logout godoc
// @Summary User logout
// @Description Logout user and invalidate token
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ApiResponse "Logout successful"
// @Failure 401 {object} models.ApiResponse "Not authenticated"
// @Router /auth/logout [post]
func Logout(c *gin.Context) {
	// Get user info dari middleware context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  false,
			"message": "User not authenticated",
		})
		return
	}

	// Logout successful (dalam production, bisa simpan token di blacklist)
	c.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Logout successful",
		"data": gin.H{
			"user_id": userID,
		},
	})
}

