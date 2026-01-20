package docs

import (
	"github.com/swaggo/swag"
)

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "ITI Doorz API",
    "description": "Room Booking Management System API",
    "version": "1.0"
  },
  "host": "localhost:8080",
  "basePath": "/api",
  "schemes": [
    "http"
  ],
  "paths": {
    "/auth/login": {
      "post": {
        "tags": ["Auth"],
        "summary": "User login",
        "description": "Authenticate user with username and password",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "username": {"type": "string"},
                "password": {"type": "string"}
              },
              "required": ["username", "password"]
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Login successful"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Invalid credentials"
          }
        }
      }
    },
    "/auth/logout": {
      "post": {
        "tags": ["Auth"],
        "summary": "User logout",
        "description": "Logout user and clear authentication",
        "produces": ["application/json"],
        "security": [
          {"BearerAuth": []}
        ],
        "responses": {
          "200": {
            "description": "Logout successful"
          },
          "401": {
            "description": "Unauthorized"
          }
        }
      }
    },
    "/users": {
      "get": {
        "tags": ["Users"],
        "summary": "Get all users",
        "description": "Retrieve all users from the database",
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Users list retrieved successfully"
          },
          "500": {
            "description": "Server error"
          }
        }
      },
      "post": {
        "tags": ["Users"],
        "summary": "Create user",
        "description": "Create a new user (requires authentication)",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "security": [
          {"BearerAuth": []}
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "username": {"type": "string"},
                "email": {"type": "string"},
                "password": {"type": "string"},
                "role": {"type": "string", "enum": ["admin", "user"]},
                "status": {"type": "string", "enum": ["active", "inactive"]}
              },
              "required": ["username", "email", "password"]
            }
          }
        ],
        "responses": {
          "201": {
            "description": "User created successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Unauthorized"
          }
        }
      }
    },
    "/users/{id}": {
      "get": {
        "tags": ["Users"],
        "summary": "Get user by ID",
        "description": "Retrieve a specific user by their ID",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "User ID"
          }
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "User detail retrieved successfully"
          },
          "404": {
            "description": "User not found"
          }
        }
      },
      "put": {
        "tags": ["Users"],
        "summary": "Update user",
        "description": "Update an existing user (requires authentication)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "User ID"
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "username": {"type": "string"},
                "email": {"type": "string"},
                "password": {"type": "string"},
                "role": {"type": "string", "enum": ["admin", "user"]},
                "status": {"type": "string", "enum": ["active", "inactive"]}
              }
            }
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "User updated successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Unauthorized"
          },
          "404": {
            "description": "User not found"
          }
        }
      },
      "delete": {
        "tags": ["Users"],
        "summary": "Delete user",
        "description": "Delete a user (admin only)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "User ID"
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "User deleted successfully"
          },
          "403": {
            "description": "Forbidden - admin access required"
          },
          "404": {
            "description": "User not found"
          }
        }
      }
    },
    "/rooms": {
      "get": {
        "tags": ["Rooms"],
        "summary": "Get all rooms",
        "description": "Retrieve all rooms from the database",
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Rooms list retrieved successfully"
          },
          "500": {
            "description": "Server error"
          }
        }
      },
      "post": {
        "tags": ["Rooms"],
        "summary": "Create room",
        "description": "Create a new room (admin only)",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "security": [
          {"BearerAuth": []}
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "roomName": {"type": "string"},
                "type": {"type": "string"},
                "capacity": {"type": "integer"},
                "pricePerDay": {"type": "integer"},
                "status": {"type": "string", "enum": ["available", "maintenance"]},
                "amenities": {"type": "string"},
                "description": {"type": "string"}
              },
              "required": ["roomName", "type", "capacity", "pricePerDay"]
            }
          }
        ],
        "responses": {
          "201": {
            "description": "Room created successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "403": {
            "description": "Forbidden - admin access required"
          }
        }
      }
    },
    "/rooms/{id}": {
      "get": {
        "tags": ["Rooms"],
        "summary": "Get room by ID",
        "description": "Retrieve a specific room by its ID",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Room ID"
          }
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Room detail retrieved successfully"
          },
          "404": {
            "description": "Room not found"
          }
        }
      },
      "put": {
        "tags": ["Rooms"],
        "summary": "Update room",
        "description": "Update an existing room (admin only)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Room ID"
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "roomName": {"type": "string"},
                "type": {"type": "string"},
                "capacity": {"type": "integer"},
                "pricePerDay": {"type": "integer"},
                "status": {"type": "string", "enum": ["available", "maintenance"]},
                "amenities": {"type": "string"},
                "description": {"type": "string"}
              }
            }
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Room updated successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "403": {
            "description": "Forbidden - admin access required"
          },
          "404": {
            "description": "Room not found"
          }
        }
      },
      "delete": {
        "tags": ["Rooms"],
        "summary": "Delete room",
        "description": "Delete a room (admin only)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Room ID"
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Room deleted successfully"
          },
          "403": {
            "description": "Forbidden - admin access required"
          },
          "404": {
            "description": "Room not found"
          }
        }
      }
    },
    "/bookings": {
      "get": {
        "tags": ["Bookings"],
        "summary": "Get all bookings",
        "description": "Retrieve all bookings (requires authentication)",
        "produces": ["application/json"],
        "security": [
          {"BearerAuth": []}
        ],
        "responses": {
          "200": {
            "description": "Bookings list retrieved successfully"
          },
          "401": {
            "description": "Unauthorized"
          }
        }
      },
      "post": {
        "tags": ["Bookings"],
        "summary": "Create booking",
        "description": "Create a new booking (requires authentication)",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "security": [
          {"BearerAuth": []}
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "bookingCode": {"type": "string"},
                "userName": {"type": "string"},
                "roomName": {"type": "string"},
                "checkIn": {"type": "string", "format": "date"},
                "checkOut": {"type": "string", "format": "date"},
                "status": {"type": "string", "enum": ["pending", "confirmed", "completed", "cancelled"]},
                "totalPrice": {"type": "integer"}
              },
              "required": ["userName", "roomName", "checkIn", "checkOut"]
            }
          }
        ],
        "responses": {
          "201": {
            "description": "Booking created successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Unauthorized"
          }
        }
      }
    },
    "/bookings/{id}": {
      "get": {
        "tags": ["Bookings"],
        "summary": "Get booking by ID",
        "description": "Retrieve a specific booking by its ID (requires authentication)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Booking ID"
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Booking detail retrieved successfully"
          },
          "401": {
            "description": "Unauthorized"
          },
          "404": {
            "description": "Booking not found"
          }
        }
      },
      "put": {
        "tags": ["Bookings"],
        "summary": "Update booking",
        "description": "Update an existing booking (requires authentication)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Booking ID"
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "bookingCode": {"type": "string"},
                "userName": {"type": "string"},
                "roomName": {"type": "string"},
                "checkIn": {"type": "string", "format": "date"},
                "checkOut": {"type": "string", "format": "date"},
                "status": {"type": "string", "enum": ["pending", "confirmed", "completed", "cancelled"]},
                "totalPrice": {"type": "integer"}
              }
            }
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Booking updated successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Unauthorized"
          },
          "404": {
            "description": "Booking not found"
          }
        }
      },
      "delete": {
        "tags": ["Bookings"],
        "summary": "Delete booking",
        "description": "Delete a booking (requires authentication)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Booking ID"
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Booking deleted successfully"
          },
          "401": {
            "description": "Unauthorized"
          },
          "404": {
            "description": "Booking not found"
          }
        }
      }
    },
    "/bookings/{id}/approve": {
      "patch": {
        "tags": ["Bookings"],
        "summary": "Approve booking",
        "description": "Approve an existing booking (requires authentication)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Booking ID"
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "bookingCode": {"type": "string"},
                "userName": {"type": "string"},
                "roomName": {"type": "string"},
                "checkIn": {"type": "string", "format": "date"},
                "checkOut": {"type": "string", "format": "date"},
                "status": {"type": "string", "enum": ["pending", "confirmed", "completed", "cancelled"]},
                "totalPrice": {"type": "integer"}
              }
            }
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Booking approved successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Unauthorized"
          },
          "404": {
            "description": "Booking not found"
          }
        }
      }
    },
    "/bookings/{id}/reject": {
      "patch": {
        "tags": ["Bookings"],
        "summary": "Reject booking",
        "description": "Reject an existing booking (requires authentication)",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer",
            "description": "Booking ID"
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "type": "object",
              "properties": {
                "bookingCode": {"type": "string"},
                "userName": {"type": "string"},
                "roomName": {"type": "string"},
                "checkIn": {"type": "string", "format": "date"},
                "checkOut": {"type": "string", "format": "date"},
                "status": {"type": "string", "enum": ["pending", "confirmed", "completed", "cancelled"]},
                "totalPrice": {"type": "integer"}
              }
            }
          }
        ],
        "security": [
          {"BearerAuth": []}
        ],
        "produces": ["application/json"],
        "responses": {
          "200": {
            "description": "Booking rejected successfully"
          },
          "400": {
            "description": "Bad request"
          },
          "401": {
            "description": "Unauthorized"
          },
          "404": {
            "description": "Booking not found"
          }
        }
      }
    }
  },
  "securityDefinitions": {
    "BearerAuth": {
      "type": "apiKey",
      "name": "Authorization",
      "in": "header"
    }
  }
}`

type swaggerInfo struct {
	Version     string
	Host        string
	BasePath    string
	Schemes     []string
	Title       string
	Description string
}

// SwaggerInfo holds exported Swagger Info
var SwaggerInfo = swaggerInfo{
	Version:     "1.0",
	Host:        "localhost:8080",
	BasePath:    "/api",
	Schemes:     []string{"http"},
	Title:       "ITI Doorz API",
	Description: "Room Booking Management System API",
}

type s struct{}

func (s *s) ReadDoc() string {
	return docTemplate
}

func init() {
	swag.Register("swagger", &s{})
}
