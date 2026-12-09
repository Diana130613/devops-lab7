package repository_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"example.com/employee-service/employee"
	"example.com/employee-service/repository"
)

func TestConcurrentStorage(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	var group sync.WaitGroup
	for i := 0; i < 50; i++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			id := fmt.Sprintf("employee-%d", index)
			if err := repo.CreateEmployee(ctx, employee.Employee{ID: id, Position: "Junior"}); err != nil {
				t.Error(err)
				return
			}
			if err := repo.ChangeEmployeePosition(ctx, id, "Senior"); err != nil {
				t.Error(err)
				return
			}
			e, err := repo.GetEmployeeByID(ctx, id)
			if err != nil || e.Position != "Senior" {
				t.Errorf("unexpected employee: %+v, error: %v", e, err)
			}
		}(i)
	}
	group.Wait()
	if _, err := repo.GetEmployeeByID(ctx, "missing"); !errors.Is(err, employee.ErrEmployeeNotFound) {
		t.Fatalf("got %v, want ErrEmployeeNotFound", err)
	}
	if err := repo.ChangeEmployeePosition(ctx, "missing", "Lead"); !errors.Is(err, employee.ErrEmployeeNotFound) {
		t.Fatalf("got %v, want ErrEmployeeNotFound", err)
	}
}
