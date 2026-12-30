package controllers

import (
	"errors"
	"jasaapp/middleware"
	"jasaapp/models"
	"jasaapp/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaymentController struct {
	db *gorm.DB
}

func NewPaymentController(db *gorm.DB) *PaymentController {
	return &PaymentController{db: db}
}

type CreatePaymentInput struct {
	BookingID     uint   `json:"booking_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

type UpdatePaymentStatusInput struct {
	Status models.PaymentStatus `json:"status" binding:"required,oneof=success failed"`
}

// errRejected membatalkan transaksi, pesan untuk pengguna sudah disiapkan pemanggil.
var errRejected = errors.New("rejected")

// lockBooking mengunci booking supaya pembayaran dan pembatalan tidak berjalan bersamaan.
func lockBooking(tx *gorm.DB, id uint) (*models.Booking, error) {
	var booking models.Booking
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Preload("Service", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Preload("Payment").First(&booking, id).Error
	return &booking, err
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

	var payment models.Payment
	status, message := http.StatusInternalServerError, "Failed to create payment"
	err := ctrl.db.Transaction(func(tx *gorm.DB) error {
		booking, err := lockBooking(tx, input.BookingID)
		if err != nil || booking.UserID != userID.(uint) {
			status, message = http.StatusNotFound, "booking tidak ditemukan"
			return errRejected
		}
		if booking.Status != models.BookingStatusConfirmed && booking.Status != models.BookingStatusCompleted {
			status, message = http.StatusConflict, "pembayaran dibuka setelah penyedia menerima booking"
			return errRejected
		}
		if booking.Payment != nil {
			if booking.Payment.Status != models.PaymentStatusFailed {
				status, message = http.StatusConflict, "booking ini sudah punya pembayaran"
				return errRejected
			}
			payment = *booking.Payment
		}
		// Nominal selalu dari server, bukan dari kiriman klien
		payment.BookingID = booking.ID
		payment.Amount = booking.AmountDue()
		payment.Status = models.PaymentStatusPending
		payment.PaymentMethod = input.PaymentMethod
		return tx.Save(&payment).Error
	})
	if err != nil {
		utils.ErrorResponse(c, status, message)
		return
	}

	utils.CreatedResponse(c, "Payment created successfully", payment)
}

// UpdateStatus dipakai penyedia untuk menandai uang sudah atau belum diterima.
func (ctrl *PaymentController) UpdateStatus(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid payment ID")
		return
	}
	var input UpdatePaymentStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	var payment models.Payment
	if err := ctrl.db.First(&payment, id).Error; err != nil {
		utils.NotFoundResponse(c, "pembayaran tidak ditemukan")
		return
	}
	status, message := http.StatusInternalServerError, "Failed to update payment"
	err = ctrl.db.Transaction(func(tx *gorm.DB) error {
		booking, err := lockBooking(tx, payment.BookingID)
		if err != nil || booking.Payment == nil || booking.Service.UserID != userID.(uint) {
			status, message = http.StatusNotFound, "pembayaran tidak ditemukan"
			return errRejected
		}
		if booking.Payment.Status != models.PaymentStatusPending {
			status, message = http.StatusConflict, "pembayaran ini sudah diproses"
			return errRejected
		}
		payment = *booking.Payment
		return tx.Model(&payment).Update("status", input.Status).Error
	})
	if err != nil {
		utils.ErrorResponse(c, status, message)
		return
	}

	utils.SuccessResponse(c, "Payment status updated successfully", payment)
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
