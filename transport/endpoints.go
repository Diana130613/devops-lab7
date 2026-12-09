package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"example.com/employee-service/employee"
)

// Структуры запросов и ответов для трёх операций
type CreateRequest struct {
	Employee employee.Employee
}

type CreateResponse struct {
	ID string `json:"id"`
}

type GetByIDRequest struct {
	ID string
}

type GetByIDResponse struct {
	Employee employee.Employee `json:"employee"`
}

type ChangePositionRequest struct {
	ID       string
	Position string
}

type ChangePositionResponse struct{}

// Endpoints объединяет три эндпоинта сервиса
type Endpoints struct {
	Create         endpoint.Endpoint
	GetByID        endpoint.Endpoint
	ChangePosition endpoint.Endpoint
}

// MakeEndpoints связывает запросы с методами сервисного слоя
func MakeEndpoints(s employee.Service) Endpoints {
	return Endpoints{
		Create: func(ctx context.Context, request interface{}) (interface{}, error) {
			req := request.(CreateRequest)
			id, err := s.Create(ctx, req.Employee)
			return CreateResponse{ID: id}, err
		},
		GetByID: func(ctx context.Context, request interface{}) (interface{}, error) {
			req := request.(GetByIDRequest)
			e, err := s.GetByID(ctx, req.ID)
			return GetByIDResponse{Employee: e}, err
		},
		ChangePosition: func(ctx context.Context, request interface{}) (interface{}, error) {
			req := request.(ChangePositionRequest)
			err := s.ChangePosition(ctx, req.ID, req.Position)
			return ChangePositionResponse{}, err
		},
	}
}
