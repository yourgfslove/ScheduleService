package service

import (
	"context"
	"fmt"

	"schedule-service/internal/interceptor"
	"schedule-service/internal/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) ListShowers(ctx context.Context) ([]model.Shower, error) {
	dormID := interceptor.DormitoryID(ctx)
	if dormID == "" {
		return nil, status.Error(codes.InvalidArgument, "missing dormitory id")
	}
	return s.showers.ListByDormitory(ctx, dormID)
}

func (s *Service) CreateShower(ctx context.Context, sh *model.Shower) (*model.Shower, error) {
	if !interceptor.IsCommandantOrAdmin(ctx) {
		return nil, status.Error(codes.PermissionDenied, "only COMMANDANT or ADMIN can create showers")
	}
	dormID := interceptor.DormitoryID(ctx)
	if dormID == "" {
		return nil, status.Error(codes.InvalidArgument, "missing dormitory id")
	}
	sh.DormitoryID = dormID

	id, err := s.showers.Create(ctx, sh)
	if err != nil {
		return nil, fmt.Errorf("create shower: %w", err)
	}
	s.metrics.ShowersCreated.Inc()
	return s.showers.GetByID(ctx, id)
}

func (s *Service) UpdateShower(ctx context.Context, sh *model.Shower) (*model.Shower, error) {
	if !interceptor.IsCommandantOrAdmin(ctx) {
		return nil, status.Error(codes.PermissionDenied, "only COMMANDANT or ADMIN can update showers")
	}
	existing, err := s.showers.GetByID(ctx, sh.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, status.Error(codes.NotFound, "shower not found")
	}
	if existing.DormitoryID != interceptor.DormitoryID(ctx) {
		return nil, status.Error(codes.PermissionDenied, "dormitory mismatch")
	}
	if err := s.showers.Update(ctx, sh); err != nil {
		return nil, err
	}
	return s.showers.GetByID(ctx, sh.ID)
}

func (s *Service) DeleteShower(ctx context.Context, id string) error {
	if !interceptor.IsCommandantOrAdmin(ctx) {
		return status.Error(codes.PermissionDenied, "only COMMANDANT or ADMIN can delete showers")
	}
	existing, err := s.showers.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return status.Error(codes.NotFound, "shower not found")
	}
	if existing.DormitoryID != interceptor.DormitoryID(ctx) {
		return status.Error(codes.PermissionDenied, "dormitory mismatch")
	}
	return s.showers.Delete(ctx, id)
}
