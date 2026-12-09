package implementation

import (
	"context"
	"time"

	"github.com/google/uuid"

	"example.com/employee-service/employee"
)

type service struct {
	repository employee.Repository
}

// NewService создаёт сервис, который использует переданное хранилище
func NewService(repo employee.Repository) employee.Service {
	return &service{repository: repo}
}

// Create назначает ID и дату приёма, затем сохраняет сотрудника
func (s *service) Create(ctx context.Context, e employee.Employee) (string, error) {
	e.ID = uuid.New().String()
	e.HiredOn = time.Now().Unix()
	if err := s.repository.CreateEmployee(ctx, e); err != nil {
		return "", err
	}
	return e.ID, nil
}

// GetByID запрашивает карточку у хранилища
func (s *service) GetByID(ctx context.Context, id string) (employee.Employee, error) {
	return s.repository.GetEmployeeByID(ctx, id)
}

// ChangePosition передаёт хранилищу ID и новую должность
func (s *service) ChangePosition(ctx context.Context, id, position string) error {
	return s.repository.ChangeEmployeePosition(ctx, id, position)
}
