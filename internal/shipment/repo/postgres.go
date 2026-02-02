package repo

import (
	"context"
	"github.com/jmoiron/sqlx"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Shipment struct {
	ID         string
	Route      string
	Price      float64
	Status     string
	CustomerID string
	CreatedAt  time.Time
}

type Repository struct {
	db     *sqlx.DB
	tracer trace.Tracer
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		db:     db,
		tracer: otel.Tracer("shipment-repo"),
	}
}

func (r *Repository) CreateShipment(ctx context.Context, route string, price float64, customerID string) (*Shipment, error) {
	ctx, span := r.tracer.Start(ctx, "repo.CreateShipment")
	defer span.End()

	span.SetAttributes(
		attribute.String("route", route),
		attribute.Float64("price", price),
		attribute.String("customer_id", customerID),
	)

	shipment := &Shipment{
		ID:         uuid.New().String(),
		Route:      route,
		Price:      price,
		Status:     "CREATED",
		CustomerID: customerID,
		CreatedAt:  time.Now(),
	}

	query := `
		INSERT INTO shipments (id, route, price, status, customer_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		shipment.ID,
		shipment.Route,
		shipment.Price,
		shipment.Status,
		shipment.CustomerID,
		shipment.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(attribute.String("shipment.id", shipment.ID))
	return shipment, nil
}

func (r *Repository) GetShipmentByID(ctx context.Context, id string) (*Shipment, error) {
	ctx, span := r.tracer.Start(ctx, "repo.GetShipmentByID")
	defer span.End()

	span.SetAttributes(attribute.String("shipment.id", id))

	var shipment Shipment
	query := `
		SELECT id, route, price, status, customer_id, created_at
		FROM shipments
		WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&shipment.ID,
		&shipment.Route,
		&shipment.Price,
		&shipment.Status,
		&shipment.CustomerID,
		&shipment.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	return &shipment, nil
}
