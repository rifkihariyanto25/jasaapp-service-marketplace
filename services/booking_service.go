package services

import (
	"errors"
	"fmt"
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

type UpdateBookingDurationInput struct {
	Duration int `json:"duration" binding:"required,gt=0,lte=1440"` // menit, paling lama sehari
}

type BookingService interface {
	GetSlots(serviceID uint, date string) ([]models.Slot, error)
	Create(userID uint, input CreateBookingInput) (*models.Booking, error)
	GetByUser(userID uint) ([]models.Booking, error)
	GetByProvider(providerID uint) ([]models.Booking, error)
	UpdateStatus(id uint, userID uint, input UpdateBookingStatusInput) (*models.Booking, error)
	UpdateDuration(id uint, userID uint, input UpdateBookingDurationInput) (*models.Booking, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
	serviceRepo repository.ServiceRepository
}

func NewBookingService(bookingRepo repository.BookingRepository, serviceRepo repository.ServiceRepository) BookingService {
	return &bookingService{bookingRepo: bookingRepo, serviceRepo: serviceRepo}
}

func parseDate(date string) (time.Time, error) {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return d, errors.New("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}
	return d, nil
}

func slotsOn(repo repository.BookingRepository, service *models.Service, date time.Time) ([]models.Slot, error) {
	taken, err := repo.FindActiveNear(service.UserID, &models.Booking{BookingDate: date, Duration: 24 * 60})
	if err != nil {
		return nil, err
	}
	return service.Slots(date, taken, time.Now()), nil
}

func (s *bookingService) GetSlots(serviceID uint, date string) ([]models.Slot, error) {
	day, err := parseDate(date)
	if err != nil {
		return nil, err
	}
	service, err := s.serviceRepo.FindByID(serviceID)
	if err != nil {
		return nil, errors.New("jasa tidak ditemukan")
	}
	return slotsOn(s.bookingRepo, service, day)
}

func (s *bookingService) Create(userID uint, input CreateBookingInput) (*models.Booking, error) {
	if !utils.IsValidTime(input.BookingTime) {
		return nil, errors.New("format jam tidak valid, gunakan HH:MM")
	}
	bookingDate, err := parseDate(input.BookingDate)
	if err != nil {
		return nil, err
	}

	booking := &models.Booking{
		UserID:      userID,
		ServiceID:   input.ServiceID,
		BookingDate: bookingDate,
		BookingTime: input.BookingTime,
		Status:      models.BookingStatusPending,
	}

	errPast := errors.New("jadwal yang dipilih sudah lewat")
	errClosed := errors.New("jam ini tidak tersedia, pilih jam yang ada di daftar")
	errTaken := errors.New("jadwal ini sudah dipesan, pilih jam lain")
	errOwn := errors.New("tidak bisa memesan jasa sendiri")
	err = s.bookingRepo.WithServiceLocked(input.ServiceID, func(repo repository.BookingRepository, service *models.Service) error {
		if service.UserID == userID {
			return errOwn
		}
		booking.Duration = service.Duration
		booking.Price = service.Price

		// Aturan yang sama dengan daftar jam yang dilihat pemesan
		slots, err := slotsOn(repo, service, bookingDate)
		if err != nil {
			return err
		}
		for _, slot := range slots {
			if slot.Time != booking.BookingTime {
				continue
			}
			switch slot.Status {
			case models.SlotPast:
				return errPast
			case models.SlotBooked:
				return errTaken
			}
			return repo.Create(booking)
		}
		return errClosed
	})
	switch {
	case err == nil:
		return booking, nil
	case errors.Is(err, errTaken), errors.Is(err, errOwn), errors.Is(err, errPast), errors.Is(err, errClosed):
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

// UpdateDuration dipakai penyedia saat perkiraan lama pengerjaan berubah. Harga tidak ikut berubah.
func (s *bookingService) UpdateDuration(id uint, userID uint, input UpdateBookingDurationInput) (*models.Booking, error) {
	var rejected error // alasan yang boleh dibaca pengguna
	err := s.bookingRepo.WithBookingLocked(id, func(repo repository.BookingRepository, booking *models.Booking) error {
		if booking.Service.UserID != userID {
			rejected = errors.New("booking tidak ditemukan")
			return rejected
		}
		if booking.Status != models.BookingStatusPending && booking.Status != models.BookingStatusConfirmed {
			rejected = errors.New("durasi pesanan yang selesai atau batal tidak bisa diubah")
			return rejected
		}
		// Memendekkan selalu boleh, yang diperiksa hanya perpanjangan
		if input.Duration > booking.Duration {
			booking.Duration = input.Duration
			near, err := repo.FindActiveNear(userID, booking)
			if err != nil {
				return err
			}
			if other := booking.FindOverlap(near); other != nil {
				rejected = fmt.Errorf("durasi ini menabrak pesanan lain yang mulai %s WIB", other.Start().Format("02-01-2006 15:04"))
				return rejected
			}
		}
		return repo.UpdateDuration(id, input.Duration)
	})
	switch {
	case err == nil:
		return s.bookingRepo.FindByID(id)
	case rejected != nil:
		return nil, rejected
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, errors.New("booking tidak ditemukan")
	default:
		return nil, errors.New("gagal mengubah durasi")
	}
}
