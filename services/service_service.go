package services

import (
	"errors"
	"jasaapp/models"
	"jasaapp/repository"
	"jasaapp/utils"
)

type CreateServiceInput struct {
	Name        string  `json:"name" binding:"required,min=2,max=150"`
	Description string  `json:"description"`
	Category    string  `json:"category" binding:"required"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Duration    int     `json:"duration" binding:"required,gt=0"`
}

type UpdateServiceInput struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Duration    int     `json:"duration"`
}

type ServiceService interface {
	Create(userID uint, input CreateServiceInput) (*models.Service, error)
	GetAll(category string) ([]models.Service, error)
	GetByUser(userID uint) ([]models.Service, error)
	GetByID(id uint) (*models.Service, error)
	Update(id uint, userID uint, input UpdateServiceInput) (*models.Service, error)
	Delete(id uint, userID uint) error
}

type serviceService struct {
	serviceRepo repository.ServiceRepository
}

func NewServiceService(serviceRepo repository.ServiceRepository) ServiceService {
	return &serviceService{serviceRepo: serviceRepo}
}

func (s *serviceService) Create(userID uint, input CreateServiceInput) (*models.Service, error) {
	service := &models.Service{
		UserID:      userID,
		Name:        utils.SanitizeString(input.Name),
		Description: utils.SanitizeString(input.Description),
		Category:    utils.SanitizeString(input.Category),
		Price:       input.Price,
		Duration:    input.Duration,
	}

	if err := s.serviceRepo.Create(service); err != nil {
		return nil, errors.New("failed to create service")
	}
	return service, nil
}

func (s *serviceService) GetAll(category string) ([]models.Service, error) {
	return s.serviceRepo.FindAll(category)
}

func (s *serviceService) GetByUser(userID uint) ([]models.Service, error) {
	return s.serviceRepo.FindByUserID(userID)
}

func (s *serviceService) GetByID(id uint) (*models.Service, error) {
	service, err := s.serviceRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("service not found")
	}
	return service, nil
}

func (s *serviceService) Update(id uint, userID uint, input UpdateServiceInput) (*models.Service, error) {
	service, err := s.serviceRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("service not found")
	}

	if service.UserID != userID {
		return nil, errors.New("unauthorized: you don't own this service")
	}

	if input.Name != "" {
		service.Name = utils.SanitizeString(input.Name)
	}
	if input.Description != "" {
		service.Description = utils.SanitizeString(input.Description)
	}
	if input.Category != "" {
		service.Category = utils.SanitizeString(input.Category)
	}
	if input.Price > 0 {
		service.Price = input.Price
	}
	if input.Duration > 0 {
		service.Duration = input.Duration
	}

	if err := s.serviceRepo.Update(service); err != nil {
		return nil, errors.New("failed to update service")
	}
	return service, nil
}

func (s *serviceService) Delete(id uint, userID uint) error {
	service, err := s.serviceRepo.FindByID(id)
	if err != nil {
		return errors.New("service not found")
	}
	if service.UserID != userID {
		return errors.New("unauthorized: you don't own this service")
	}

	return s.serviceRepo.Delete(id, userID)
}
