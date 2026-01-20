package handlers

import (
	"rajaswa/iti-doors/repository"
)

var (
	userRepo    *repository.UserRepository
	roomRepo    *repository.RoomRepository
	bookingRepo *repository.BookingRepository
)

// SetRepositories initializes the repositories
func SetRepositories(ur *repository.UserRepository, rr *repository.RoomRepository, br *repository.BookingRepository) {
	userRepo = ur
	roomRepo = rr
	bookingRepo = br
}
