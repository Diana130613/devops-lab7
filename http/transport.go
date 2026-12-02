package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-kit/kit/log"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"

	"example.com/employee-service/employee"
	"example.com/employee-service/transport"
)

var errInvalidJSON = errors.New("invalid JSON body")

// NewService связывает HTTP-маршруты с эндпоинтами Go kit
func NewService(endpoints transport.Endpoints, logger log.Logger) http.Handler {
	r := mux.NewRouter()
	options := []kithttp.ServerOption{
		kithttp.ServerErrorLogger(logger),
		kithttp.ServerErrorEncoder(encodeError),
	}
	r.Methods("POST").Path("/employees").Handler(kithttp.NewServer(
		endpoints.Create, decodeCreateRequest, encodeResponse, options...,
	))
	r.Methods("GET").Path("/employees/{id}").Handler(kithttp.NewServer(
		endpoints.GetByID, decodeGetByIDRequest, encodeResponse, options...,
	))
	r.Methods("PATCH").Path("/employees/{id}/position").Handler(kithttp.NewServer(
		endpoints.ChangePosition, decodeChangePositionRequest, encodeResponse, options...,
	))
	return r
}

// decodeCreateRequest читает данные сотрудника из JSON
func decodeCreateRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req transport.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req.Employee); err != nil {
		return nil, errInvalidJSON
	}
	return req, nil
}

// decodeGetByIDRequest берёт ID из адреса запроса
func decodeGetByIDRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return transport.GetByIDRequest{ID: mux.Vars(r)["id"]}, nil
}

// decodeChangePositionRequest читает ID из адреса, а должность из JSON
func decodeChangePositionRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var body struct {
		Position string `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, errInvalidJSON
	}
	return transport.ChangePositionRequest{ID: mux.Vars(r)["id"], Position: body.Position}, nil
}

// encodeResponse отправляет результат клиенту в JSON
func encodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}

// encodeError отправляет сообщение об ошибке и подходящий HTTP-статус
func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, employee.ErrEmployeeNotFound):
		status = http.StatusNotFound
	case errors.Is(err, errInvalidJSON):
		status = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// HTTP-статус уже отправлен; ошибку записи нельзя заменить новым ответом.
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}
