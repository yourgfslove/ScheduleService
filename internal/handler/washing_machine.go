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

func (h *Handler) GetWashingMachines(ctx context.Context, _ *pb.GetWashingMachinesRequest) (*pb.GetWashingMachinesResponse, error) {
	ctx = interceptor.Extract(ctx)
	list, err := h.svc.ListWashingMachines(ctx)
	if err != nil {
		h.log.Error("GetWashingMachines failed", zap.Error(err))
		return nil, err
	}
	resp := &pb.GetWashingMachinesResponse{}
	for i := range list {
		resp.Machines = append(resp.Machines, toProtoMachine(&list[i]))
	}
	return resp, nil
}

func (h *Handler) CreateWashingMachine(ctx context.Context, req *pb.CreateWashingMachineRequest) (*pb.WashingMachineResponse, error) {
	ctx = interceptor.Extract(ctx)
	wm := &model.WashingMachine{Location: req.Location}
	result, err := h.svc.CreateWashingMachine(ctx, wm)
	if err != nil {
		h.log.Error("CreateWashingMachine failed", zap.Error(err))
		return nil, err
	}
	return &pb.WashingMachineResponse{Machine: toProtoMachine(result)}, nil
}

func (h *Handler) UpdateWashingMachine(ctx context.Context, req *pb.UpdateWashingMachineRequest) (*pb.WashingMachineResponse, error) {
	ctx = interceptor.Extract(ctx)
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	wm := &model.WashingMachine{ID: req.Id, Location: req.Location}
	result, err := h.svc.UpdateWashingMachine(ctx, wm)
	if err != nil {
		h.log.Error("UpdateWashingMachine failed", zap.Error(err))
		return nil, err
	}
	return &pb.WashingMachineResponse{Machine: toProtoMachine(result)}, nil
}

func (h *Handler) DeleteWashingMachine(ctx context.Context, req *pb.DeleteWashingMachineRequest) (*emptypb.Empty, error) {
	ctx = interceptor.Extract(ctx)
	if err := h.svc.DeleteWashingMachine(ctx, req.Id); err != nil {
		h.log.Error("DeleteWashingMachine failed", zap.String("id", req.Id), zap.Error(err))
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ── Bookings ───────────────────────────────────────────────────────

func (h *Handler) CreateBooking(ctx context.Context, req *pb.CreateBookingRequest) (*pb.WashingMachineResponse, error) {
	ctx = interceptor.Extract(ctx)
	result, err := h.svc.CreateBooking(ctx, req.WashingMachineId, req.FromMinutes, req.TillMinutes)
	if err != nil {
		h.log.Error("CreateBooking failed", zap.Error(err))
		return nil, err
	}
	return &pb.WashingMachineResponse{Machine: toProtoMachine(result)}, nil
}

func (h *Handler) DeleteBooking(ctx context.Context, req *pb.DeleteBookingRequest) (*pb.WashingMachineResponse, error) {
	ctx = interceptor.Extract(ctx)
	result, err := h.svc.DeleteBooking(ctx, req.WashingMachineId, req.FromMinutes, req.TillMinutes)
	if err != nil {
		h.log.Error("DeleteBooking failed", zap.Error(err))
		return nil, err
	}
	return &pb.WashingMachineResponse{Machine: toProtoMachine(result)}, nil
}

// ── converters ─────────────────────────────────────────────────────

func toProtoMachine(wm *model.WashingMachine) *pb.WashingMachineInfo {
	info := &pb.WashingMachineInfo{
		Id:          wm.ID,
		DormitoryId: wm.DormitoryID,
		Location:    wm.Location,
		CreatedAt:   timestamppb.New(wm.CreatedAt),
	}
	for i := range wm.Bookings {
		info.Bookings = append(info.Bookings, toProtoBooking(&wm.Bookings[i]))
	}
	return info
}

func toProtoBooking(b *model.Booking) *pb.BookingInfo {
	return &pb.BookingInfo{
		Id:               b.ID,
		WashingMachineId: b.WashingMachineID,
		UserId:           b.UserID,
		BookingDate:      b.BookingDate.Format("2006-01-02"),
		FromMinutes:      b.FromMinutes,
		TillMinutes:      b.TillMinutes,
		CreatedAt:        timestamppb.New(b.CreatedAt),
	}
}
