package controllers

import (
	"jasaapp/middleware"
	"jasaapp/models"
	"jasaapp/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReviewController struct {
	db *gorm.DB
}

func NewReviewController(db *gorm.DB) *ReviewController {
	return &ReviewController{db: db}
}

type CreateReviewInput struct {
	ServiceID uint   `json:"service_id" binding:"required"`
	Rating    int    `json:"rating" binding:"required,min=1,max=5"`
	Comment   string `json:"comment"`
}

func (ctrl *ReviewController) Create(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		utils.UnauthorizedResponse(c, "Unauthorized")
		return
	}

	var input CreateReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	// Cek apakah service ada
	var service models.Service
	if err := ctrl.db.First(&service, input.ServiceID).Error; err != nil {
		utils.NotFoundResponse(c, "jasa tidak ditemukan")
		return
	}

	// Cek apakah user sudah pernah review service ini
	var existingReview models.Review
	if err := ctrl.db.Where("user_id = ? AND service_id = ?", userID, input.ServiceID).First(&existingReview).Error; err == nil {
		utils.ErrorResponse(c, http.StatusConflict, "kamu sudah memberi ulasan untuk jasa ini")
		return
	}

	// Cek apakah user punya booking completed untuk service ini
	var completedBooking models.Booking
	if err := ctrl.db.Where(
		"user_id = ? AND service_id = ? AND status = ?",
		userID,
		input.ServiceID,
		models.BookingStatusCompleted,
	).First(&completedBooking).Error; err != nil {
		utils.ErrorResponse(c, http.StatusForbidden, "ulasan bisa diberikan setelah pesanan selesai")
		return
	}

	review := models.Review{
		UserID:    userID.(uint),
		ServiceID: input.ServiceID,
		Rating:    input.Rating,
		Comment:   input.Comment,
	}

	if err := ctrl.db.Create(&review).Error; err != nil {
		utils.InternalServerErrorResponse(c, "gagal mengirim ulasan")
		return
	}

	ctrl.db.Preload("User", models.PublicProfile).First(&review, review.ID)
	utils.CreatedResponse(c, "Review created successfully", review)
}

func (ctrl *ReviewController) GetByService(c *gin.Context) {
	serviceID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid service ID")
		return
	}

	var reviews []models.Review
	if err := ctrl.db.Preload("User", models.PublicProfile).
		Where("service_id = ?", serviceID).
		Order("created_at DESC").
		Find(&reviews).Error; err != nil {
		utils.InternalServerErrorResponse(c, "Failed to fetch reviews")
		return
	}

	// Hitung rata-rata rating
	type ReviewStats struct {
		Reviews     []models.Review `json:"reviews"`
		TotalReview int             `json:"total_reviews"`
		AvgRating   float64         `json:"avg_rating"`
	}

	var totalRating int
	for _, r := range reviews {
		totalRating += r.Rating
	}

	var avgRating float64
	if len(reviews) > 0 {
		avgRating = float64(totalRating) / float64(len(reviews))
	}

	utils.SuccessResponse(c, "Reviews retrieved successfully", ReviewStats{
		Reviews:     reviews,
		TotalReview: len(reviews),
		AvgRating:   avgRating,
	})
}
