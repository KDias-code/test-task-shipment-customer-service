package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"shipment_customer_service/internal/shipment/service"
)

type Handler struct {
	service *service.Service
	tracer  trace.Tracer
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		service: svc,
		tracer:  otel.Tracer("shipment-http-handler"),
	}
}

type CreateShipmentRequest struct {
	Route    string   `json:"route"`
	Price    float64  `json:"price"`
	Customer Customer `json:"customer"`
}

type Customer struct {
	IDN string `json:"idn"`
}

type CreateShipmentResponse struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	CustomerID string `json:"customerId"`
}

type GetShipmentResponse struct {
	ID         string  `json:"id"`
	Route      string  `json:"route"`
	Price      float64 `json:"price"`
	Status     string  `json:"status"`
	CustomerID string  `json:"customerId"`
	CreatedAt  string  `json:"created_at"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) CreateShipment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ctx, span := h.tracer.Start(ctx, "http.CreateShipment")
	defer span.End()

	traceID := span.SpanContext().TraceID().String()
	log.Printf("trace_id=%s method=POST path=/api/v1/shipments", traceID)

	var req CreateShipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request body")
		log.Printf("trace_id=%s error=invalid_request: %v", traceID, err)
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	span.SetAttributes(
		attribute.String("route", req.Route),
		attribute.Float64("price", req.Price),
		attribute.String("idn", req.Customer.IDN),
	)

	shipment, err := h.service.CreateShipment(ctx, req.Route, req.Price, req.Customer.IDN)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		log.Printf("trace_id=%s error=%v", traceID, err)
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := CreateShipmentResponse{
		ID:         shipment.ID,
		Status:     shipment.Status,
		CustomerID: shipment.CustomerID,
	}

	span.SetAttributes(
		attribute.String("shipment.id", shipment.ID),
		attribute.String("customer.id", shipment.CustomerID),
	)

	log.Printf("trace_id=%s shipment_id=%s customer_id=%s created", traceID, shipment.ID, shipment.CustomerID)

	respondJSON(w, http.StatusCreated, response)
}

func (h *Handler) GetShipment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ctx, span := h.tracer.Start(ctx, "http.GetShipment")
	defer span.End()

	vars := mux.Vars(r)
	id := vars["id"]

	traceID := span.SpanContext().TraceID().String()
	log.Printf("trace_id=%s method=GET path=/api/v1/shipments/%s", traceID, id)

	span.SetAttributes(attribute.String("shipment.id", id))

	shipment, err := h.service.GetShipment(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		log.Printf("trace_id=%s error=%v", traceID, err)
		respondError(w, http.StatusNotFound, "shipment not found")
		return
	}

	response := GetShipmentResponse{
		ID:         shipment.ID,
		Route:      shipment.Route,
		Price:      shipment.Price,
		Status:     shipment.Status,
		CustomerID: shipment.CustomerID,
		CreatedAt:  shipment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	respondJSON(w, http.StatusOK, response)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}
