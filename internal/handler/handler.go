package handler

import (
	pb "schedule-service/gen/schedule"
	"schedule-service/internal/service"

	"go.uber.org/zap"
)

type Handler struct {
	pb.UnimplementedScheduleServiceServer
	svc *service.Service
	log *zap.Logger
}

func New(svc *service.Service, log *zap.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}
