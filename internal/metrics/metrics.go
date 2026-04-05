package metrics

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type Metrics struct {
	ShowersCreated  prometheus.Counter
	MachinesCreated prometheus.Counter
	BookingsCreated prometheus.Counter
	GRPCRequests    *prometheus.CounterVec
	GRPCDuration    *prometheus.HistogramVec
}

func New() *Metrics {
	return &Metrics{
		ShowersCreated: promauto.NewCounter(prometheus.CounterOpts{
			Name: "schedule_showers_created_total",
			Help: "Total showers created",
		}),
		MachinesCreated: promauto.NewCounter(prometheus.CounterOpts{
			Name: "schedule_washing_machines_created_total",
			Help: "Total washing machines created",
		}),
		BookingsCreated: promauto.NewCounter(prometheus.CounterOpts{
			Name: "schedule_bookings_created_total",
			Help: "Total bookings created",
		}),
		GRPCRequests: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "schedule_grpc_requests_total",
			Help: "Total gRPC requests",
		}, []string{"method", "status"}),
		GRPCDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "schedule_grpc_request_duration_seconds",
			Help:    "gRPC request latency in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "status"}),
	}
}

func (m *Metrics) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		elapsed := time.Since(start).Seconds()

		st, _ := status.FromError(err)
		code := st.Code().String()

		m.GRPCRequests.WithLabelValues(info.FullMethod, code).Inc()
		m.GRPCDuration.WithLabelValues(info.FullMethod, code).Observe(elapsed)

		return resp, err
	}
}
