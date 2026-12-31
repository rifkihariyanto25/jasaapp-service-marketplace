package repository

import (
	"errors"
	"jasaapp/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrServiceHasActiveBookings = errors.New("jasa masih punya pesanan aktif, selesaikan atau tolak dulu")

// ServiceFilter menyaring dan membagi halaman daftar jasa.
type ServiceFilter struct {
	Category string
	Search   string
	Page     int
	Limit    int
}

type ServiceRepository interface {
	Create(service *models.Service) error
	FindAll(filter ServiceFilter) ([]models.Service, int64, error)
	FindByID(id uint) (*models.Service, error)
	FindByUserID(userID uint) ([]models.Service, error)
	Update(service *models.Service) error
	Delete(id uint, userID uint) error
}

type serviceRepository struct {
	db *gorm.DB
}

func NewServiceRepository(db *gorm.DB) ServiceRepository {
	return &serviceRepository{db: db}
}

func (r *serviceRepository) Create(service *models.Service) error {
	return r.db.Create(service).Error
}

func (r *serviceRepository) FindAll(filter ServiceFilter) ([]models.Service, int64, error) {
	var services []models.Service
	var total int64
	query := r.db.Model(&models.Service{})
	if filter.Category != "" {
		query = query.Where("LOWER(category) = LOWER(?)", filter.Category)
	}
	if filter.Search != "" {
		// strpos mencari teks apa adanya, jadi % dan _ tidak dianggap wildcard
		query = query.Where("strpos(LOWER(name), LOWER(?)) > 0 OR strpos(LOWER(description), LOWER(?)) > 0", filter.Search, filter.Search)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Preload("User", models.PublicProfile).
		Order("id DESC").Offset((filter.Page - 1) * filter.Limit).Limit(filter.Limit).
		Find(&services).Error
	return services, total, err
}

func (r *serviceRepository) FindByID(id uint) (*models.Service, error) {
	var service models.Service
	err := r.db.Preload("User", models.PublicProfile).First(&service, id).Error
	if err != nil {
		return nil, err
	}
	return &service, nil
}

func (r *serviceRepository) FindByUserID(userID uint) ([]models.Service, error) {
	var services []models.Service
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&services).Error
	return services, err
}

func (r *serviceRepository) Update(service *models.Service) error {
	return r.db.Omit("User").Save(service).Error
}

func (r *serviceRepository) Delete(id uint, userID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var service models.Service
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", userID).First(&service, id).Error; err != nil {
			return err
		}
		var active int64
		if err := tx.Model(&models.Booking{}).
			Where("service_id = ? AND status IN ?", id, models.ActiveBookingStatuses).
			Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return ErrServiceHasActiveBookings
		}
		return tx.Delete(&service).Error
	})
}
