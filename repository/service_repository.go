package repository

import (
	"jasaapp/models"

	"gorm.io/gorm"
)

type ServiceRepository interface {
	Create(service *models.Service) error
	FindAll(category string) ([]models.Service, error)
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

func (r *serviceRepository) FindAll(category string) ([]models.Service, error) {
	var services []models.Service
	query := r.db.Preload("User")
	if category != "" {
		query = query.Where("category = ?", category)
	}
	err := query.Find(&services).Error
	return services, err
}

func (r *serviceRepository) FindByID(id uint) (*models.Service, error) {
	var service models.Service
	err := r.db.Preload("User").First(&service, id).Error
	if err != nil {
		return nil, err
	}
	return &service, nil
}

func (r *serviceRepository) FindByUserID(userID uint) ([]models.Service, error) {
	var services []models.Service
	err := r.db.Where("user_id = ?", userID).Find(&services).Error
	return services, err
}

func (r *serviceRepository) Update(service *models.Service) error {
	return r.db.Save(service).Error
}

func (r *serviceRepository) Delete(id uint, userID uint) error {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Service{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
