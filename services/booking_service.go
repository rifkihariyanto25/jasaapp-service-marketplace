package services

import (
	"errors"
	"jasaapp/models"
	"jasaapp/repository"
	"jasaapp/utils"
	"time"

	"gorm.io/gorm"
)

type CreateBookingInput struct {
	ServiceID   uint   `json:"service_id" binding:"required"`
	BookingDate string `json:"booking_date" binding:"required"` // format: YYYY-MM-DD
	BookingTime string `json:"booking_time" binding:"required"` // format: HH:MM (WIB)
}

type UpdateBookingStatusInput struct {
	Status string `json:"status" binding:"required"`
}

type BookingService interface {
	Create(userID uint, input CreateBookingInput) (*models.Booking, error)
	GetByUser(userID uint) ([]models.Booking, error)
	GetByProvider(providerID uint) ([]models.Booking, error)
	UpdateStatus(id uint, userID uint, input UpdateBookingStatusInput) (*models.Booking, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
}

func NewBookingService(bookingRepo repository.BookingRepository) BookingService {
	return &bookingService{bookingRepo: bookingRepo}
}

func (s *bookingService) Create(userID uint, input CreateBookingInput) (*models.Booking, error) {
	if !utils.IsValidTime(input.BookingTime) {
		return nil, errors.New("format jam tidak valid, gunakan HH:MM")
	}
	bookingDate, err := time.Parse("2006-01-02", input.BookingDate)
	if err != nil {
		return nil, errors.New("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	booking := &models.Booking{
		UserID:      userID,
		ServiceID:   input.ServiceID,
		BookingDate: bookingDate,
		BookingTime: input.BookingTime,
		Status:      models.BookingStatusPending,
	}
	if booking.Start().Before(time.Now()) {
		return nil, errors.New("jadwal yang dipilih sudah lewat")
	}

	errTaken := errors.New("jadwal ini sudah dipesan, pilih jam lain")
	errOwn := errors.New("tidak bisa memesan jasa sendiri")
	err = s.bookingRepo.WithServiceLocked(input.ServiceID, func(repo repository.BookingRepository, service *models.Service) error {
		if service.UserID == userID {
			return errOwn
		}
		booking.Duration = service.Duration
		booking.Price = service.Price

		existing, err := repo.FindActiveNear(service.UserID, booking)
		if err != nil {
			return err
		}
		if booking.FindOverlap(existing) != nil {
			return errTaken
		}
		return repo.Create(booking)
	})
	switch {
	case err == nil:
		return booking, nil
	case errors.Is(err, errTaken), errors.Is(err, errOwn):
		return nil, err
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, errors.New("jasa tidak ditemukan")
	default:
		return nil, errors.New("gagal membuat booking")
	}
}

func (s *bookingService) GetByUser(userID uint) ([]models.Booking, error) {
	return s.bookingRepo.FindByUserID(userID)
}

func (s *bookingService) GetByProvider(providerID uint) ([]models.Booking, error) {
	return s.bookingRepo.FindByProviderID(providerID)
}

// canChangeStatus: pelanggan hanya bisa membatalkan, penyedia yang menerima dan menyelesaikan.
// Status completed dan cancelled bersifat akhir.
func canChangeStatus(byProvider bool, from, to models.BookingStatus) bool {
	switch to {
	case models.BookingStatusConfirmed:
		return byProvider && from == models.BookingStatusPending
	case models.BookingStatusCompleted:
		return byProvider && from == models.BookingStatusConfirmed
	case models.BookingStatusCancelled:
		return from == models.BookingStatusPending || from == models.BookingStatusConfirmed
	}
	return false
}

func (s *bookingService) UpdateStatus(id uint, userID uint, input UpdateBookingStatusInput) (*models.Booking, error) {
	status := models.BookingStatus(input.Status)
	errNotFound := errors.New("booking tidak ditemukan")
	errNotAllowed := errors.New("status booking tidak bisa diubah ke pilihan ini")
	errPaid := errors.New("booking yang sudah lunas tidak bisa dibatalkan")
	errDouble := errors.New("kamu sudah menerima pesanan lain di jam yang sama")

	err := s.bookingRepo.WithBookingLocked(id, func(repo repository.BookingRepository, booking *models.Booking) error {
		byProvider := booking.Service.UserID == userID
		if !byProvider && booking.UserID != userID {
			return errNotFound
		}
		if !canChangeStatus(byProvider, booking.Status, status) {
			return errNotAllowed
		}
		// Data lama bisa berisi pesanan yang bertabrakan, jadi dicek lagi saat diterima
		if status == models.BookingStatusConfirmed {
			near, err := repo.FindActiveNear(userID, booking)
			if err != nil {
				return err
			}
			for i := range near {
				if near[i].ID != id && near[i].Status == models.BookingStatusConfirmed && booking.Overlaps(&near[i]) {
					return errDouble
				}
			}
		}
		if status == models.BookingStatusCancelled {
			if booking.Payment != nil && booking.Payment.Status == models.PaymentStatusSuccess {
				return errPaid
			}
			if err := repo.FailPendingPayment(id); err != nil {
				return err
			}
		}
		return repo.UpdateStatus(id, status)
	})
	switch {
	case err == nil:
		return s.bookingRepo.FindByID(id)
	case errors.Is(err, errNotFound), errors.Is(err, gorm.ErrRecordNotFound):
		return nil, errNotFound
	case errors.Is(err, errNotAllowed), errors.Is(err, errPaid), errors.Is(err, errDouble):
		return nil, err
	default:
		return nil, errors.New("gagal mengubah status booking")
	}
}
