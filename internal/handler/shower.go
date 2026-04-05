package handler

import (
	"context"

	pb "schedule-service/gen/schedule"
	"schedule-service/internal/interceptor"
	"schedule-service/internal/model"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (h *Handler) GetShowers(ctx context.Context, _ *pb.GetShowersRequest) (*pb.GetShowersResponse, error) {
	ctx = interceptor.Extract(ctx)
	list, err := h.svc.ListShowers(ctx)
	if err != nil {
		h.log.Error("GetShowers failed", zap.Error(err))
		return nil, err
	}
	resp := &pb.GetShowersResponse{}
	for i := range list {
		resp.Showers = append(resp.Showers, toProtoShower(&list[i]))
	}
	return resp, nil
}

func (h *Handler) CreateShower(ctx context.Context, req *pb.CreateShowerRequest) (*pb.ShowerResponse, error) {
	ctx = interceptor.Extract(ctx)
	sh := &model.Shower{
		Location: req.Location,
		Schedule: protoToSchedule(req.Schedule),
	}
	result, err := h.svc.CreateShower(ctx, sh)
	if err != nil {
		h.log.Error("CreateShower failed", zap.Error(err))
		return nil, err
	}
	return &pb.ShowerResponse{Shower: toProtoShower(result)}, nil
}

func (h *Handler) UpdateShower(ctx context.Context, req *pb.UpdateShowerRequest) (*pb.ShowerResponse, error) {
	ctx = interceptor.Extract(ctx)
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	sh := &model.Shower{
		ID:       req.Id,
		Location: req.Location,
		Schedule: protoToSchedule(req.Schedule),
	}
	result, err := h.svc.UpdateShower(ctx, sh)
	if err != nil {
		h.log.Error("UpdateShower failed", zap.Error(err))
		return nil, err
	}
	return &pb.ShowerResponse{Shower: toProtoShower(result)}, nil
}

func (h *Handler) DeleteShower(ctx context.Context, req *pb.DeleteShowerRequest) (*emptypb.Empty, error) {
	ctx = interceptor.Extract(ctx)
	if err := h.svc.DeleteShower(ctx, req.Id); err != nil {
		h.log.Error("DeleteShower failed", zap.String("id", req.Id), zap.Error(err))
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ── converters ─────────────────────────────────────────────────────

func toProtoShower(s *model.Shower) *pb.ShowerInfo {
	days := make([]*pb.ShowerDay, 7)
	for i := 0; i < 7; i++ {
		day := &pb.ShowerDay{}
		for _, slot := range s.Schedule[i] {
			day.Slots = append(day.Slots, &pb.ShowerSlot{
				From:   slot.From,
				Till:   slot.Till,
				Gender: slot.Gender,
			})
		}
		days[i] = day
	}
	return &pb.ShowerInfo{
		Id:          s.ID,
		DormitoryId: s.DormitoryID,
		Location:    s.Location,
		Schedule:    days,
		CreatedAt:   timestamppb.New(s.CreatedAt),
	}
}

func protoToSchedule(days []*pb.ShowerDay) model.ShowerSchedule {
	var sch model.ShowerSchedule
	for i := 0; i < 7 && i < len(days); i++ {
		if days[i] == nil {
			continue
		}
		slots := make([]model.ShowerSlot, 0, len(days[i].Slots))
		for _, s := range days[i].Slots {
			slots = append(slots, model.ShowerSlot{
				From:   s.From,
				Till:   s.Till,
				Gender: s.Gender,
			})
		}
		sch[i] = slots
	}
	return sch
}
