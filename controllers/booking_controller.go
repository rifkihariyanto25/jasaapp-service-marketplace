package controllers

import (
	"jasaapp/middleware"
	"jasaapp/services"
	"jasaapp/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BookingController struct {
	bookingService services.BookingService
}

func NewBookingController(bookingService services.BookingService) *BookingController {
	return &BookingController{bookingService: bookingService}
}

func (ctrl *BookingController) Create(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	var input services.CreateBookingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	booking, err := ctrl.bookingService.Create(userID.(uint), input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.CreatedResponse(c, "Booking created successfully", booking)
}

func (ctrl *BookingController) GetSlots(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid service ID")
		return
	}

	slots, err := ctrl.bookingService.GetSlots(uint(id), c.Query("date"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, "Slots retrieved successfully", slots)
}

func (ctrl *BookingController) GetMyBookings(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	bookings, err := ctrl.bookingService.GetByUser(userID.(uint))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch bookings")
		return
	}

	utils.SuccessResponse(c, "Bookings retrieved successfully", bookings)
}

func (ctrl *BookingController) GetIncoming(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	bookings, err := ctrl.bookingService.GetByProvider(userID.(uint))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch bookings")
		return
	}

	utils.SuccessResponse(c, "Bookings retrieved successfully", bookings)
}

func (ctrl *BookingController) UpdateStatus(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid booking ID")
		return
	}

	var input services.UpdateBookingStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	booking, err := ctrl.bookingService.UpdateStatus(uint(id), userID.(uint), input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, "Booking status updated successfully", booking)
}

func (ctrl *BookingController) UpdateDuration(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid booking ID")
		return
	}

	var input services.UpdateBookingDurationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, "durasi harus 1 sampai 1440 menit")
		return
	}

	booking, err := ctrl.bookingService.UpdateDuration(uint(id), userID.(uint), input)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, "Booking duration updated successfully", booking)
}
