package grpc

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	pb "shipment_customer_service/api/proto/customer"
	"shipment_customer_service/internal/customer/service"
)

type Server struct {
	pb.UnimplementedCustomerServiceServer
	service *service.Service
	tracer  trace.Tracer
}

func NewServer(svc *service.Service) *Server {
	return &Server{
		service: svc,
		tracer:  otel.Tracer("customer-grpc-server"),
	}
}

func (s *Server) UpsertCustomer(ctx context.Context, req *pb.UpsertCustomerRequest) (*pb.CustomerResponse, error) {
	ctx, span := s.tracer.Start(ctx, "grpc.UpsertCustomer")
	defer span.End()

	span.SetAttributes(attribute.String("idn", req.Idn))

	traceID := span.SpanContext().TraceID().String()
	log.Printf("trace_id=%s method=UpsertCustomer idn=%s", traceID, req.Idn)

	customer, err := s.service.UpsertCustomer(ctx, req.Idn)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		log.Printf("trace_id=%s error=%v", traceID, err)
		return nil, err
	}

	response := &pb.CustomerResponse{
		Id:        customer.ID,
		Idn:       customer.IDN,
		CreatedAt: customer.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	span.SetAttributes(attribute.String("customer.id", customer.ID))
	log.Printf("trace_id=%s customer_id=%s created", traceID, customer.ID)

	return response, nil
}

func (s *Server) GetCustomer(ctx context.Context, req *pb.GetCustomerRequest) (*pb.CustomerResponse, error) {
	ctx, span := s.tracer.Start(ctx, "grpc.GetCustomer")
	defer span.End()

	span.SetAttributes(attribute.String("idn", req.Idn))

	traceID := span.SpanContext().TraceID().String()
	log.Printf("trace_id=%s method=GetCustomer idn=%s", traceID, req.Idn)

	customer, err := s.service.GetCustomer(ctx, req.Idn)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		log.Printf("trace_id=%s error=%v", traceID, err)
		return nil, err
	}

	response := &pb.CustomerResponse{
		Id:        customer.ID,
		Idn:       customer.IDN,
		CreatedAt: customer.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	span.SetAttributes(attribute.String("customer.id", customer.ID))

	return response, nil
}
