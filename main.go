package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	kitgrpc "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	employeegrpc "example.com/employee-service/grpc"
	employeehttp "example.com/employee-service/http"
	"example.com/employee-service/implementation"
	pb "example.com/employee-service/proto"
	"example.com/employee-service/repository"
	"example.com/employee-service/transport"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	httpAddr := flag.String("http.addr", "127.0.0.1:8080", "HTTP listen address")
	grpcAddr := flag.String("grpc.addr", "127.0.0.1:9090", "gRPC listen address")
	flag.Parse()

	// Оба транспорта используют один сервис и одно хранилище
	logger := log.NewSyncLogger(log.NewLogfmtLogger(os.Stderr))
	logger = log.With(logger, "svc", "employee", "ts", log.DefaultTimestampUTC)
	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo)
	endpoints := transport.MakeEndpoints(svc)
	handler := employeehttp.NewService(endpoints, logger)

	// Сначала проверяем доступность обоих портов
	httpListener, err := net.Listen("tcp", *httpAddr)
	if err != nil {
		return fmt.Errorf("HTTP listen: %w", err)
	}
	defer func() { _ = httpListener.Close() }()
	grpcListener, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		return fmt.Errorf("gRPC listen: %w", err)
	}
	defer func() { _ = grpcListener.Close() }()

	httpServer := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(kitgrpc.Interceptor))
	pb.RegisterEmployeeServiceServer(grpcServer, employeegrpc.NewServer(endpoints, logger))
	reflection.Register(grpcServer)

	// Запускаем HTTP и gRPC параллельно
	errs := make(chan error, 2)
	go func() { errs <- httpServer.Serve(httpListener) }()
	go func() { errs <- grpcServer.Serve(grpcListener) }()
	_ = level.Info(logger).Log("msg", "service started", "http", *httpAddr, "grpc", *grpcAddr)

	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	var serveErr error
	select {
	case <-stop.Done():
		_ = level.Info(logger).Log("msg", "stopping service")
	case serveErr = <-errs:
	}

	// По Ctrl+C завершаем работу обоих серверов
	ctx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	if err := httpServer.Shutdown(ctx); err != nil {
		_ = httpServer.Close()
		_ = level.Error(logger).Log("msg", "HTTP shutdown", "err", err)
	}
	grpcServer.GracefulStop()
	return serveErr
}
