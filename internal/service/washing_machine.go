package service

import (
	"context"
	"fmt"
	"time"

	"schedule-service/internal/interceptor"
	"schedule-service/internal/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) ListWashingMachines(ctx context.Context) ([]model.WashingMachine, error) {
	dormID := interceptor.DormitoryID(ctx)
	if dormID == "" {
		return nil, status.Error(codes.InvalidArgument, "missing dormitory id")
	}
	list, err := s.machines.ListByDormitory(ctx, dormID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		bookings, err := s.bookings.ListLast7Days(ctx, list[i].ID)
		if err != nil {
			return nil, fmt.Errorf("list bookings: %w", err)
		}
		list[i].Bookings = bookings
	}
	return list, nil
}

func (s *Service) CreateWashingMachine(ctx context.Context, wm *model.WashingMachine) (*model.WashingMachine, error) {
	if !interceptor.IsCommandantOrAdmin(ctx) {
		return nil, status.Error(codes.PermissionDenied, "only COMMANDANT or ADMIN can create washing machines")
	}
	dormID := interceptor.DormitoryID(ctx)
	if dormID == "" {
		return nil, status.Error(codes.InvalidArgument, "missing dormitory id")
	}
	wm.DormitoryID = dormID

	id, err := s.machines.Create(ctx, wm)
	if err != nil {
		return nil, fmt.Errorf("create washing machine: %w", err)
	}
	s.metrics.MachinesCreated.Inc()
	return s.getMachineWithBookings(ctx, id)
}

func (s *Service) UpdateWashingMachine(ctx context.Context, wm *model.WashingMachine) (*model.WashingMachine, error) {
	if !interceptor.IsCommandantOrAdmin(ctx) {
		return nil, status.Error(codes.PermissionDenied, "only COMMANDANT or ADMIN can update washing machines")
	}
	existing, err := s.machines.GetByID(ctx, wm.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, status.Error(codes.NotFound, "washing machine not found")
	}
	if existing.DormitoryID != interceptor.DormitoryID(ctx) {
		return nil, status.Error(codes.PermissionDenied, "dormitory mismatch")
	}
	if err := s.machines.Update(ctx, wm); err != nil {
		return nil, err
	}
	return s.getMachineWithBookings(ctx, wm.ID)
}

func (s *Service) DeleteWashingMachine(ctx context.Context, id string) error {
	if !interceptor.IsCommandantOrAdmin(ctx) {
		return status.Error(codes.PermissionDenied, "only COMMANDANT or ADMIN can delete washing machines")
	}
	existing, err := s.machines.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return status.Error(codes.NotFound, "washing machine not found")
	}
	if existing.DormitoryID != interceptor.DormitoryID(ctx) {
		return status.Error(codes.PermissionDenied, "dormitory mismatch")
	}
	return s.machines.Delete(ctx, id)
}

// ── Bookings ───────────────────────────────────────────────────────

func (s *Service) CreateBooking(ctx context.Context, machineID string, fromMinutes, tillMinutes int32) (*model.WashingMachine, error) {
	userID := interceptor.UserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "missing user id")
	}
	dormID := interceptor.DormitoryID(ctx)
	if dormID == "" {
		return nil, status.Error(codes.InvalidArgument, "missing dormitory id")
	}
	if fromMinutes < 0 || tillMinutes > 1440 || fromMinutes >= tillMinutes {
		return nil, status.Error(codes.InvalidArgument, "invalid time slot")
	}

	machine, err := s.machines.GetByID(ctx, machineID)
	if err != nil {
		return nil, err
	}
	if machine == nil {
		return nil, status.Error(codes.NotFound, "washing machine not found")
	}
	if machine.DormitoryID != dormID {
		return nil, status.Error(codes.PermissionDenied, "dormitory mismatch")
	}

	today := time.Now().Truncate(24 * time.Hour)
	booking := &model.Booking{
		WashingMachineID: machineID,
		UserID:           userID,
		BookingDate:      today,
		FromMinutes:      fromMinutes,
		TillMinutes:      tillMinutes,
	}
	if _, err := s.bookings.Create(ctx, booking); err != nil {
		return nil, status.Errorf(codes.AlreadyExists, "create booking: %v", err)
	}
	s.metrics.BookingsCreated.Inc()

	return s.getMachineWithBookings(ctx, machineID)
}

func (s *Service) DeleteBooking(ctx context.Context, machineID string, fromMinutes, tillMinutes int32) (*model.WashingMachine, error) {
	userID := interceptor.UserID(ctx)
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "missing user id")
	}

	machine, err := s.machines.GetByID(ctx, machineID)
	if err != nil {
		return nil, err
	}
	if machine == nil {
		return nil, status.Error(codes.NotFound, "washing machine not found")
	}

	now := time.Now()
	today := now.Truncate(24 * time.Hour)
	nowMinutes := int32(now.Hour()*60 + now.Minute())

	// Booking is for "today"; only allow deletion if slot has not yet started.
	if fromMinutes <= nowMinutes {
		return nil, status.Error(codes.FailedPrecondition, "cannot delete a booking that has already started")
	}

	if err := s.bookings.Delete(ctx, machineID, today, fromMinutes); err != nil {
		return nil, status.Errorf(codes.NotFound, "delete booking: %v", err)
	}

	return s.getMachineWithBookings(ctx, machineID)
}

func (s *Service) getMachineWithBookings(ctx context.Context, id string) (*model.WashingMachine, error) {
	wm, err := s.machines.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if wm == nil {
		return nil, status.Error(codes.NotFound, "washing machine not found")
	}
	bookings, err := s.bookings.ListLast7Days(ctx, id)
	if err != nil {
		return nil, err
	}
	wm.Bookings = bookings
	return wm, nil
}
