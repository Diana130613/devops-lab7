package main_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	employeegrpc "example.com/employee-service/grpc"
	employeehttp "example.com/employee-service/http"
	"example.com/employee-service/implementation"
	pb "example.com/employee-service/proto"
	"example.com/employee-service/repository"
	"example.com/employee-service/transport"
	"github.com/go-kit/kit/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func newTestService(t *testing.T) (http.Handler, pb.EmployeeServiceClient) {
	t.Helper()
	endpoints := transport.MakeEndpoints(implementation.NewService(repository.NewMemoryRepository()))
	logger := log.NewNopLogger()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterEmployeeServiceServer(server, employeegrpc.NewServer(endpoints, logger))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	connection, err := grpc.NewClient("passthrough:///test",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return employeehttp.NewService(endpoints, logger), pb.NewEmployeeServiceClient(connection)
}

func request(t *testing.T, handler http.Handler, method, path, body string, want int, result interface{}) {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != want {
		t.Fatalf("%s %s: got status %d, want %d; body=%s", method, path, response.Code, want, response.Body.String())
	}
	if result != nil {
		if err := json.Unmarshal(response.Body.Bytes(), result); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
}

// Проверяем полный путь запроса и общее хранилище HTTP и gRPC.
func TestSharedHTTPAndGRPCStorage(t *testing.T) {
	handler, client := newTestService(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var created transport.CreateResponse
	request(t, handler, http.MethodPost, "/employees",
		`{"full_name":"Test Employee","position":"Developer","salary":100000}`,
		http.StatusOK, &created)
	if created.ID == "" {
		t.Fatal("service did not assign ID")
	}
	found, err := client.GetByID(ctx, &pb.GetByIDRequest{Id: created.ID})
	if err != nil {
		t.Fatal(err)
	}
	if found.Employee.FullName != "Test Employee" || found.Employee.HiredOn == 0 || found.Employee.Salary != 100000 {
		t.Fatalf("unexpected employee: %v", found.Employee)
	}
	if _, err := client.ChangePosition(ctx, &pb.ChangePositionRequest{Id: created.ID, Position: "Lead"}); err != nil {
		t.Fatal(err)
	}
	var httpFound transport.GetByIDResponse
	request(t, handler, http.MethodGet, "/employees/"+created.ID, "", http.StatusOK, &httpFound)
	if httpFound.Employee.Position != "Lead" {
		t.Fatal("HTTP did not see gRPC update")
	}
	grpcCreated, err := client.Create(ctx, &pb.CreateRequest{FullName: "Second Employee", Position: "Tester", Salary: 80000})
	if err != nil {
		t.Fatal(err)
	}
	if grpcCreated.Id == "" || grpcCreated.Id == created.ID {
		t.Fatal("IDs must be nonempty and unique")
	}
	request(t, handler, http.MethodPatch, "/employees/"+grpcCreated.Id+"/position",
		`{"position":"Senior Tester"}`, http.StatusOK, nil)
	updated, err := client.GetByID(ctx, &pb.GetByIDRequest{Id: grpcCreated.Id})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Employee.Position != "Senior Tester" {
		t.Fatal("gRPC did not see HTTP update")
	}
}

func TestTransportErrors(t *testing.T) {
	handler, client := newTestService(t)
	for _, test := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodPost, "/employees", "{broken", http.StatusBadRequest},
		{http.MethodPatch, "/employees/missing/position", "{broken", http.StatusBadRequest},
		{http.MethodGet, "/employees/missing", "", http.StatusNotFound},
		{http.MethodPatch, "/employees/missing/position", `{"position":"Lead"}`, http.StatusNotFound},
	} {
		t.Run(test.method+test.path+test.body, func(t *testing.T) {
			request(t, handler, test.method, test.path, test.body, test.status, nil)
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := client.GetByID(ctx, &pb.GetByIDRequest{Id: "missing"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("GetByID: got %v, want NotFound", err)
	}
	_, err = client.ChangePosition(ctx, &pb.ChangePositionRequest{Id: "missing", Position: "Lead"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("ChangePosition: got %v, want NotFound", err)
	}
}

// Клиент получает корректный JSON Content-Type и тело ответа.
func TestHTTPContentType(t *testing.T) {
	handler, _ := newTestService(t)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/employees/missing", nil))
	if response.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatal("wrong Content-Type")
	}
	if !json.Valid(response.Body.Bytes()) {
		t.Fatal("response must contain valid JSON")
	}
}
