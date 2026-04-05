package service

import (
	"schedule-service/internal/metrics"
	"schedule-service/internal/repository"

	"go.uber.org/zap"
)

type Service struct {
	showers  *repository.ShowerRepo
	machines *repository.WashingMachineRepo
	bookings *repository.BookingRepo
	log      *zap.Logger
	metrics  *metrics.Metrics
}

func New(
	showers *repository.ShowerRepo,
	machines *repository.WashingMachineRepo,
	bookings *repository.BookingRepo,
	log *zap.Logger,
	m *metrics.Metrics,
) *Service {
	return &Service{
		showers:  showers,
		machines: machines,
		bookings: bookings,
		log:      log,
		metrics:  m,
	}
}
