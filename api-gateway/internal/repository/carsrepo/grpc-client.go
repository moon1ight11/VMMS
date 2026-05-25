package carsrepo

import (
	"api-gateway/internal/config"
	"api-gateway/pkg/logger"
	pb "api-gateway/proto"
	"fmt"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// сам клиент грпс
type GRPCClient struct {
	conn   *grpc.ClientConn
	client pb.AutoServiceClient
	logger logger.Logger
	tracer trace.Tracer
}

// конструктор клиента
func NewGRPCClient(cfg *config.Config, logger logger.Logger, tracer trace.Tracer) (*GRPCClient, error) {
	// регистрация параметров соединения
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithConnectParams(grpc.ConnectParams{
			MinConnectTimeout: cfg.GRPC.Timeout,
		}),
		grpc.WithDefaultServiceConfig(fmt.Sprintf(`{
            "methodConfig": [{
                "name": [{"service": "autoservice.AutoService"}],
                "retryPolicy": {
                    "maxAttempts": %d,
                    "initialBackoff": "0.1s",
                    "maxBackoff": "1s",
                    "backoffMultiplier": 2,
                    "retryableStatusCodes": ["UNAVAILABLE", "DEADLINE_EXCEEDED"]
                }
            }]
        }`, cfg.GRPC.MaxRetries)),
	}

	// создание соединения
	conn, err := grpc.NewClient(fmt.Sprintf("%s:%s", cfg.GRPC.Host, cfg.GRPC.Port), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auto service: %w", err)
	}

	// возвращаем установленное соединение с клиентом
	return &GRPCClient{
		conn:   conn,
		client: pb.NewAutoServiceClient(conn),
		logger: logger,
		tracer: tracer,
	}, nil
}

// закрытие соединения с грпс
func (c *GRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
