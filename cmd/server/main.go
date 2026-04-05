package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "schedule-service/gen/schedule"
	"schedule-service/internal/config"
	"schedule-service/internal/handler"
	"schedule-service/internal/metrics"
	"schedule-service/internal/repository"
	"schedule-service/internal/service"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("db connect", zap.Error(err))
	}
	defer pool.Close()

	m := metrics.New()

	svc := service.New(
		repository.NewShowerRepo(pool),
		repository.NewWashingMachineRepo(pool),
		repository.NewBookingRepo(pool),
		logger,
		m,
	)

	h := handler.New(svc, logger)

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(m.UnaryInterceptor()))
	pb.RegisterScheduleServiceServer(grpcServer, h)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Fatal("listen grpc", zap.Error(err))
	}

	go func() {
		logger.Info("grpc server started", zap.String("port", cfg.GRPCPort))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("grpc serve", zap.Error(err))
		}
	}()

	httpMux := http.NewServeMux()
	httpMux.Handle("/metrics", promhttp.Handler())

	httpServer := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: httpMux}
	go func() {
		logger.Info("http /metrics started", zap.String("port", cfg.HTTPPort))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("http serve", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down…")
	grpcServer.GracefulStop()
	httpServer.Shutdown(ctx)
}
