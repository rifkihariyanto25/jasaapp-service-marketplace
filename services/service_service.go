package services

import (
	"errors"
	"jasaapp/models"
	"jasaapp/repository"
	"jasaapp/utils"
	"strings"
)

type CreateServiceInput struct {
	Name        string            `json:"name" binding:"required,min=2,max=150"`
	Description string            `json:"description"`
	Category    string            `json:"category" binding:"required"`
	Price       float64           `json:"price" binding:"required,gt=0"`
	Duration    int               `json:"duration" binding:"required,gt=0"`
	Hours       []models.OpenHour `json:"hours"`
}

type UpdateServiceInput struct {
	Name        string            `json:"name"`
	Description *string           `json:"description"` // nil berarti tidak diubah, kosong berarti dihapus
	Category    string            `json:"category"`
	Price       float64           `json:"price"`
	Duration    int               `json:"duration"`
	Hours       []models.OpenHour `json:"hours"`
}

type ServiceService interface {
	Create(userID uint, input CreateServiceInput) (*models.Service, error)
	GetAll(filter repository.ServiceFilter) ([]models.Service, int64, error)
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

// normalizeCategory menyamakan huruf supaya "Teknologi" dan "teknologi" menjadi satu kategori.
func normalizeCategory(category string) string {
	return strings.ToLower(utils.SanitizeString(category))
}

// validateHours memastikan jam buka benar dan jasanya sempat dikerjakan minimal di satu hari.
func validateHours(hours []models.OpenHour, duration int) error {
	seen := map[int]bool{}
	longest := 0
	for _, h := range hours {
		if h.Day < 0 || h.Day > 6 || seen[h.Day] {
			return errors.New("hari buka tidak valid")
		}
		seen[h.Day] = true
		if !utils.IsValidTime(h.Open) || !utils.IsValidTime(h.Close) {
			return errors.New("jam buka tidak valid, gunakan HH:MM")
		}
		start, end := h.Range()
		if start >= end {
			return errors.New("jam tutup harus setelah jam buka")
		}
		longest = max(longest, end-start)
	}
	if duration > longest {
		return errors.New("durasi jasa lebih lama dari jam buka")
	}
	return nil
}

func (s *serviceService) Create(userID uint, input CreateServiceInput) (*models.Service, error) {
	if len(input.Hours) == 0 {
		input.Hours = models.DefaultHours()
	}
	if err := validateHours(input.Hours, input.Duration); err != nil {
		return nil, err
	}

	service := &models.Service{
		UserID:      userID,
		Name:        utils.SanitizeString(input.Name),
		Description: utils.SanitizeString(input.Description),
		Category:    normalizeCategory(input.Category),
		Price:       input.Price,
		Duration:    input.Duration,
		Hours:       input.Hours,
	}

	if err := s.serviceRepo.Create(service); err != nil {
		return nil, errors.New("failed to create service")
	}
	return service, nil
}

func (s *serviceService) GetAll(filter repository.ServiceFilter) ([]models.Service, int64, error) {
	return s.serviceRepo.FindAll(filter)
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
	if input.Description != nil {
		service.Description = utils.SanitizeString(*input.Description)
	}
	if input.Category != "" {
		service.Category = normalizeCategory(input.Category)
	}
	if input.Price > 0 {
		service.Price = input.Price
	}
	if input.Duration > 0 {
		service.Duration = input.Duration
	}
	if len(input.Hours) > 0 {
		service.Hours = input.Hours
	}
	if err := validateHours(service.Hours, service.Duration); err != nil {
		return nil, err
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
