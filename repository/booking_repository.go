package repository

import (
	"jasaapp/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BookingRepository interface {
	// WithServiceLocked mengunci penyedia dan jasanya, supaya semua pesanan ke penyedia itu diproses bergantian.
	WithServiceLocked(serviceID uint, fn func(repo BookingRepository, service *models.Service) error) error
	// WithBookingLocked mengunci penyedia dan booking selama booking diperiksa dan diubah.
	WithBookingLocked(id uint, fn func(repo BookingRepository, booking *models.Booking) error) error
	Create(booking *models.Booking) error
	FindByID(id uint) (*models.Booking, error)
	FindByUserID(userID uint) ([]models.Booking, error)
	FindByProviderID(providerID uint) ([]models.Booking, error)
	FindActiveNear(providerID uint, booking *models.Booking) ([]models.Booking, error)
	UpdateStatus(id uint, status models.BookingStatus) error
	UpdateDuration(id uint, minutes int) error
	FailPendingPayment(bookingID uint) error
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

// withDeleted membuat jasa yang sudah dihapus tetap muncul di riwayat booking.
func withDeleted(db *gorm.DB) *gorm.DB {
	return db.Unscoped()
}

// lockProvider memakai NO KEY UPDATE supaya tidak saling mengunci dengan foreign key bookings.user_id.
func lockProvider(tx *gorm.DB, providerID uint) error {
	return tx.Unscoped().Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).
		Select("id").First(&models.User{}, providerID).Error
}

func (r *bookingRepository) WithServiceLocked(serviceID uint, fn func(BookingRepository, *models.Service) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var service models.Service
		if err := tx.Select("id", "user_id").First(&service, serviceID).Error; err != nil {
			return err
		}
		if err := lockProvider(tx, service.UserID); err != nil {
			return err
		}
		service = models.Service{}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&service, serviceID).Error; err != nil {
			return err
		}
		return fn(&bookingRepository{db: tx}, &service)
	})
}

func (r *bookingRepository) WithBookingLocked(id uint, fn func(BookingRepository, *models.Booking) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var service models.Service
		if err := tx.Unscoped().Select("services.user_id").
			Joins("JOIN bookings ON bookings.service_id = services.id").
			Where("bookings.id = ?", id).Take(&service).Error; err != nil {
			return err
		}
		if err := lockProvider(tx, service.UserID); err != nil {
			return err
		}
		var booking models.Booking
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Service", withDeleted).Preload("Payment").
			First(&booking, id).Error
		if err != nil {
			return err
		}
		return fn(&bookingRepository{db: tx}, &booking)
	})
}

func (r *bookingRepository) Create(booking *models.Booking) error {
	return r.db.Create(booking).Error
}

func (r *bookingRepository) FindByID(id uint) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.Preload("User").Preload("Service", withDeleted).Preload("Payment").First(&booking, id).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) FindByUserID(userID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Preload("Service", withDeleted).Preload("Payment").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) FindByProviderID(providerID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Preload("User").Preload("Service", withDeleted).Preload("Payment").
		Where("service_id IN (?)", r.providerServiceIDs(providerID)).
		Order("created_at DESC").
		Find(&bookings).Error
	return bookings, err
}

// providerServiceIDs mencakup jasa yang sudah dihapus karena riwayat booking-nya masih ada.
func (r *bookingRepository) providerServiceIDs(providerID uint) *gorm.DB {
	return r.db.Unscoped().Model(&models.Service{}).Select("id").Where("user_id = ?", providerID)
}

// FindActiveNear mengambil booking aktif di semua jasa penyedia yang mungkin bertabrakan, termasuk yang melewati tengah malam.
func (r *bookingRepository) FindActiveNear(providerID uint, booking *models.Booking) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Where(
		"service_id IN (?) AND status IN ? AND booking_date <= ? AND booking_date + (duration + 1440) * interval '1 minute' >= ?",
		r.providerServiceIDs(providerID),
		models.ActiveBookingStatuses,
		booking.BookingDate.AddDate(0, 0, booking.Duration/1440+1),
		booking.BookingDate,
	).Find(&bookings).Error
	return bookings, err
}

func (r *bookingRepository) UpdateStatus(id uint, status models.BookingStatus) error {
	return r.db.Model(&models.Booking{}).Where("id = ?", id).Update("status", status).Error
}

func (r *bookingRepository) UpdateDuration(id uint, minutes int) error {
	return r.db.Model(&models.Booking{}).Where("id = ?", id).Update("duration", minutes).Error
}

func (r *bookingRepository) FailPendingPayment(bookingID uint) error {
	return r.db.Model(&models.Payment{}).
		Where("booking_id = ? AND status = ?", bookingID, models.PaymentStatusPending).
		Update("status", models.PaymentStatusFailed).Error
}
