package grpc

import (
	"context"
	"errors"

	"github.com/go-kit/kit/log"
	kitgrpc "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"example.com/employee-service/employee"
	pb "example.com/employee-service/proto"
	"example.com/employee-service/transport"
)

type server struct {
	pb.UnimplementedEmployeeServiceServer
	create         kitgrpc.Handler
	getByID        kitgrpc.Handler
	changePosition kitgrpc.Handler
}

// NewServer связывает gRPC-методы с общими эндпоинтами Go kit
func NewServer(endpoints transport.Endpoints, logger log.Logger) pb.EmployeeServiceServer {
	options := []kitgrpc.ServerOption{kitgrpc.ServerErrorLogger(logger)}
	return &server{
		create: kitgrpc.NewServer(
			endpoints.Create, decodeCreateRequest, encodeCreateResponse, options...,
		),
		getByID: kitgrpc.NewServer(
			endpoints.GetByID, decodeGetByIDRequest, encodeGetByIDResponse, options...,
		),
		changePosition: kitgrpc.NewServer(
			endpoints.ChangePosition, decodeChangePositionRequest, encodeChangePositionResponse, options...,
		),
	}
}

func (s *server) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	_, response, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}
	return response.(*pb.CreateResponse), nil
}

func (s *server) GetByID(ctx context.Context, req *pb.GetByIDRequest) (*pb.GetByIDResponse, error) {
	_, response, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}
	return response.(*pb.GetByIDResponse), nil
}

func (s *server) ChangePosition(ctx context.Context, req *pb.ChangePositionRequest) (*pb.ChangePositionResponse, error) {
	_, response, err := s.changePosition.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}
	return response.(*pb.ChangePositionResponse), nil
}

// Преобразуем сообщения protobuf в запросы общих эндпоинтов
func decodeCreateRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*pb.CreateRequest)
	return transport.CreateRequest{Employee: employee.Employee{
		FullName: req.GetFullName(),
		Position: req.GetPosition(),
		Salary:   req.GetSalary(),
	}}, nil
}

func decodeGetByIDRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*pb.GetByIDRequest)
	return transport.GetByIDRequest{ID: req.GetId()}, nil
}

func decodeChangePositionRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*pb.ChangePositionRequest)
	return transport.ChangePositionRequest{ID: req.GetId(), Position: req.GetPosition()}, nil
}

// Преобразуем ответы общих эндпоинтов в сообщения protobuf
func encodeCreateResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.CreateResponse)
	return &pb.CreateResponse{Id: resp.ID}, nil
}

func encodeGetByIDResponse(_ context.Context, response interface{}) (interface{}, error) {
	e := response.(transport.GetByIDResponse).Employee
	return &pb.GetByIDResponse{Employee: &pb.Employee{
		Id:       e.ID,
		FullName: e.FullName,
		Position: e.Position,
		Salary:   e.Salary,
		HiredOn:  e.HiredOn,
	}}, nil
}

func encodeChangePositionResponse(_ context.Context, _ interface{}) (interface{}, error) {
	return &pb.ChangePositionResponse{}, nil
}

// Переводим ошибку сервиса в подходящий gRPC-статус
func encodeError(err error) error {
	if errors.Is(err, employee.ErrEmployeeNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.Internal, err.Error())
}
