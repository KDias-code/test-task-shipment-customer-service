package service

import (
	"context"
	"fmt"
	"regexp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	grpcclient "shipment_customer_service/internal/shipment/grpc"
	"shipment_customer_service/internal/shipment/repo"
)

type Service struct {
	repo           *repo.Repository
	customerClient *grpcclient.CustomerClient
	tracer         trace.Tracer
}

func NewService(repo *repo.Repository, customerClient *grpcclient.CustomerClient) *Service {
	return &Service{
		repo:           repo,
		customerClient: customerClient,
		tracer:         otel.Tracer("shipment-service"),
	}
}

func (s *Service) CreateShipment(ctx context.Context, route string, price float64, idn string) (*repo.Shipment, error) {
	ctx, span := s.tracer.Start(ctx, "service.CreateShipment")
	defer span.End()

	span.SetAttributes(
		attribute.String("route", route),
		attribute.Float64("price", price),
		attribute.String("idn", idn),
	)

	if err := s.validateIDN(idn); err != nil {
		span.RecordError(err)
		return nil, err
	}

	if route == "" {
		err := fmt.Errorf("route cannot be empty")
		span.RecordError(err)
		return nil, err
	}

	if price <= 0 {
		err := fmt.Errorf("price must be greater than 0")
		span.RecordError(err)
		return nil, err
	}

	customerID, err := s.customerClient.UpsertCustomer(ctx, idn)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to upsert customer: %w", err)
	}

	span.SetAttributes(attribute.String("customer.id", customerID))

	shipment, err := s.repo.CreateShipment(ctx, route, price, customerID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to create shipment: %w", err)
	}

	return shipment, nil
}

func (s *Service) GetShipment(ctx context.Context, id string) (*repo.Shipment, error) {
	ctx, span := s.tracer.Start(ctx, "service.GetShipment")
	defer span.End()

	span.SetAttributes(attribute.String("shipment.id", id))

	shipment, err := s.repo.GetShipmentByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to get shipment: %w", err)
	}

	return shipment, nil
}

func (s *Service) validateIDN(idn string) error {
	matched, _ := regexp.MatchString(`^\d{12}$`, idn)
	if !matched {
		return fmt.Errorf("invalid IDN: must be exactly 12 digits")
	}
	return nil
}
