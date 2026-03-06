package services

import (
	"errors"
	"jasaapp/models"
	"jasaapp/repository"
	"strconv"
	"strings"
	"time"
)

type CreateBookingInput struct {
	ServiceID   uint   `json:"service_id" binding:"required"`
	BookingDate string `json:"booking_date" binding:"required"` // format: YYYY-MM-DD
	BookingTime string `json:"booking_time" binding:"required"` // format: HH:MM
	Duration    int    `json:"duration" binding:"required,gt=0"`
}

type UpdateBookingStatusInput struct {
	Status string `json:"status" binding:"required"`
}

type BookingService interface {
	Create(userID uint, input CreateBookingInput) (*models.Booking, error)
	GetByUser(userID uint) ([]models.Booking, error)
	UpdateStatus(id uint, userID uint, input UpdateBookingStatusInput) (*models.Booking, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
	serviceRepo repository.ServiceRepository
}

func NewBookingService(bookingRepo repository.BookingRepository, serviceRepo repository.ServiceRepository) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		serviceRepo: serviceRepo,
	}
}

func timeStringToMinutes(t string) (int, error) {
	parts := strings.Split(t, ":")
	if len(parts) != 2 {
		return 0, errors.New("invalid time format, use HH:MM")
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil || hours < 0 || hours > 23 {
		return 0, errors.New("invalid hours in time")
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, errors.New("invalid minutes in time")
	}
	return hours*60 + minutes, nil
}

func hasTimeOverlap(start1, duration1, start2, duration2 int) bool {
	end1 := start1 + duration1
	end2 := start2 + duration2
	return start1 < end2 && start2 < end1
}

func (s *bookingService) Create(userID uint, input CreateBookingInput) (*models.Booking, error) {
	// Validate time format
	if _, err := timeStringToMinutes(input.BookingTime); err != nil {
		return nil, err
	}

	// Parse booking date
	bookingDate, err := time.Parse("2006-01-02", input.BookingDate)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}

	// Pastikan booking tidak di masa lalu
	if bookingDate.Before(time.Now().Truncate(24 * time.Hour)) {
		return nil, errors.New("booking date cannot be in the past")
	}

	// Cek apakah service ada
	service, err := s.serviceRepo.FindByID(input.ServiceID)
	if err != nil {
		return nil, errors.New("service not found")
	}

	// Cek double booking: ambil semua booking aktif pada service & tanggal yg sama
	existingBookings, err := s.bookingRepo.FindByServiceAndDate(input.ServiceID, bookingDate)
	if err != nil {
		return nil, errors.New("failed to check existing bookings")
	}

	newStart, _ := timeStringToMinutes(input.BookingTime)
	for _, existing := range existingBookings {
		existStart, err := timeStringToMinutes(existing.BookingTime)
		if err != nil {
			continue
		}
		if hasTimeOverlap(newStart, input.Duration, existStart, existing.Duration) {
			return nil, errors.New("double booking detected: time slot is already taken for this service")
		}
	}

	// Gunakan durasi dari service jika tidak disertakan, abaikan jika input.Duration ada
	_ = service // service dipakai untuk validasi keberadaan

	booking := &models.Booking{
		UserID:      userID,
		ServiceID:   input.ServiceID,
		BookingDate: bookingDate,
		BookingTime: input.BookingTime,
		Duration:    input.Duration,
		Status:      models.BookingStatusPending,
	}

	if err := s.bookingRepo.Create(booking); err != nil {
		return nil, errors.New("failed to create booking")
	}

	return booking, nil
}

func (s *bookingService) GetByUser(userID uint) ([]models.Booking, error) {
	return s.bookingRepo.FindByUserID(userID)
}

func (s *bookingService) UpdateStatus(id uint, userID uint, input UpdateBookingStatusInput) (*models.Booking, error) {
	validStatuses := map[string]models.BookingStatus{
		"pending":   models.BookingStatusPending,
		"confirmed": models.BookingStatusConfirmed,
		"completed": models.BookingStatusCompleted,
		"cancelled": models.BookingStatusCancelled,
	}

	status, ok := validStatuses[input.Status]
	if !ok {
		return nil, errors.New("invalid status value")
	}

	if err := s.bookingRepo.UpdateStatus(id, userID, status); err != nil {
		return nil, errors.New("booking not found or unauthorized")
	}

	return s.bookingRepo.FindByID(id)
}
