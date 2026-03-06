package controllers

import (
	"jasaapp/middleware"
	"jasaapp/models"
	"jasaapp/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PaymentController struct {
	db *gorm.DB
}

func NewPaymentController(db *gorm.DB) *PaymentController {
	return &PaymentController{db: db}
}

type CreatePaymentInput struct {
	BookingID     uint    `json:"booking_id" binding:"required"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
}

func (ctrl *PaymentController) Create(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	var input CreatePaymentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	// Validasi booking milik user ini
	var booking models.Booking
	if err := ctrl.db.Where("id = ? AND user_id = ?", input.BookingID, userID).First(&booking).Error; err != nil {
		utils.NotFoundResponse(c, "Booking not found or does not belong to you")
		return
	}

	// Cek apakah sudah ada payment untuk booking ini
	var existingPayment models.Payment
	if err := ctrl.db.Where("booking_id = ?", input.BookingID).First(&existingPayment).Error; err == nil {
		utils.ErrorResponse(c, http.StatusConflict, "Payment for this booking already exists")
		return
	}

	payment := models.Payment{
		BookingID:     input.BookingID,
		Amount:        input.Amount,
		Status:        models.PaymentStatusPending,
		PaymentMethod: input.PaymentMethod,
	}

	if err := ctrl.db.Create(&payment).Error; err != nil {
		utils.InternalServerErrorResponse(c, "Failed to create payment")
		return
	}

	utils.CreatedResponse(c, "Payment created successfully", payment)
}

func (ctrl *PaymentController) GetMyPayments(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	var payments []models.Payment
	if err := ctrl.db.Preload("Booking").
		Joins("JOIN bookings ON bookings.id = payments.booking_id").
		Where("bookings.user_id = ? AND bookings.deleted_at IS NULL AND payments.deleted_at IS NULL", userID).
		Order("payments.created_at DESC").
		Find(&payments).Error; err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch payments")
		return
	}

	utils.SuccessResponse(c, "Payments retrieved successfully", payments)
}
