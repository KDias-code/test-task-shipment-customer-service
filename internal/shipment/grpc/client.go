package grpc

import (
	"context"
	"fmt"
	"log"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "shipment_customer_service/api/proto/customer"
)

type CustomerClient struct {
	client pb.CustomerServiceClient
	conn   *grpc.ClientConn
	tracer trace.Tracer
}

func NewCustomerClient(address string) (*CustomerClient, error) {
	conn, err := grpc.Dial(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to customer service: %w", err)
	}

	return &CustomerClient{
		client: pb.NewCustomerServiceClient(conn),
		conn:   conn,
		tracer: otel.Tracer("shipment-grpc-client"),
	}, nil
}

func (c *CustomerClient) Close() error {
	return c.conn.Close()
}

func (c *CustomerClient) UpsertCustomer(ctx context.Context, idn string) (string, error) {
	ctx, span := c.tracer.Start(ctx, "grpc-client.UpsertCustomer")
	defer span.End()

	span.SetAttributes(attribute.String("idn", idn))

	traceID := span.SpanContext().TraceID().String()
	log.Printf("trace_id=%s calling customer-service UpsertCustomer idn=%s", traceID, idn)

	req := &pb.UpsertCustomerRequest{
		Idn: idn,
	}

	resp, err := c.client.UpsertCustomer(ctx, req)
	if err != nil {
		span.RecordError(err)
		log.Printf("trace_id=%s error calling customer-service: %v", traceID, err)
		return "", fmt.Errorf("failed to upsert customer: %w", err)
	}

	span.SetAttributes(attribute.String("customer.id", resp.Id))
	log.Printf("trace_id=%s customer-service returned customer_id=%s", traceID, resp.Id)

	return resp.Id, nil
}
