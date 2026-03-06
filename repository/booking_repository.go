package repository

import (
	"jasaapp/models"
	"time"

	"gorm.io/gorm"
)

type BookingRepository interface {
	Create(booking *models.Booking) error
	FindByID(id uint) (*models.Booking, error)
	FindByUserID(userID uint) ([]models.Booking, error)
	FindByServiceAndDate(serviceID uint, bookingDate time.Time) ([]models.Booking, error)
	UpdateStatus(id uint, userID uint, status models.BookingStatus) error
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(booking *models.Booking) error {
	return r.db.Create(booking).Error
}

func (r *bookingRepository) FindByID(id uint) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.Preload("User").Preload("Service").Preload("Payment").First(&booking, id).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) FindByUserID(userID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Preload("Service").Preload("Payment").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) FindByServiceAndDate(serviceID uint, bookingDate time.Time) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Where(
		"service_id = ? AND booking_date = ? AND status NOT IN (?)",
		serviceID,
		bookingDate,
		[]string{string(models.BookingStatusCancelled)},
	).Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) UpdateStatus(id uint, userID uint, status models.BookingStatus) error {
	result := r.db.Model(&models.Booking{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
