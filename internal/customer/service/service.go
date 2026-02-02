package service

import (
	"context"
	"fmt"
	"regexp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"shipment_customer_service/internal/customer/repo"
)

type Service struct {
	repo   *repo.Repository
	tracer trace.Tracer
}

func NewService(repo *repo.Repository) *Service {
	return &Service{
		repo:   repo,
		tracer: otel.Tracer("customer-service"),
	}
}

func (s *Service) UpsertCustomer(ctx context.Context, idn string) (*repo.Customer, error) {
	ctx, span := s.tracer.Start(ctx, "service.UpsertCustomer")
	defer span.End()

	span.SetAttributes(attribute.String("idn", idn))

	if err := s.validateIDN(idn); err != nil {
		span.RecordError(err)
		return nil, err
	}

	customer, err := s.repo.UpsertCustomer(ctx, idn)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	return customer, nil
}

func (s *Service) GetCustomer(ctx context.Context, idn string) (*repo.Customer, error) {
	ctx, span := s.tracer.Start(ctx, "service.GetCustomer")
	defer span.End()

	span.SetAttributes(attribute.String("idn", idn))

	if err := s.validateIDN(idn); err != nil {
		span.RecordError(err)
		return nil, err
	}

	customer, err := s.repo.GetCustomerByIDN(ctx, idn)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	return customer, nil
}

func (s *Service) validateIDN(idn string) error {
	matched, _ := regexp.MatchString(`^\d{12}$`, idn)
	if !matched {
		return fmt.Errorf("invalid IDN: must be exactly 12 digits")
	}
	return nil
}
