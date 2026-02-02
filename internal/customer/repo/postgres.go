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

type Customer struct {
	ID        string
	IDN       string
	CreatedAt time.Time
}

type Repository struct {
	db     *sqlx.DB
	tracer trace.Tracer
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		db:     db,
		tracer: otel.Tracer("customer-repo"),
	}
}

func (r *Repository) UpsertCustomer(ctx context.Context, idn string) (*Customer, error) {
	ctx, span := r.tracer.Start(ctx, "repo.UpsertCustomer")
	defer span.End()

	span.SetAttributes(attribute.String("idn", idn))

	var customer Customer
	query := `
		INSERT INTO customers (id, idn, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (idn) DO UPDATE SET idn = EXCLUDED.idn
		RETURNING id, idn, created_at
	`

	id := uuid.New().String()
	now := time.Now()

	err := r.db.QueryRowContext(ctx, query, id, idn, now).Scan(
		&customer.ID,
		&customer.IDN,
		&customer.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(attribute.String("customer.id", customer.ID))
	return &customer, nil
}

func (r *Repository) GetCustomerByIDN(ctx context.Context, idn string) (*Customer, error) {
	ctx, span := r.tracer.Start(ctx, "repo.GetCustomerByIDN")
	defer span.End()

	span.SetAttributes(attribute.String("idn", idn))

	var customer Customer
	query := `SELECT id, idn, created_at FROM customers WHERE idn = $1`

	err := r.db.QueryRowContext(ctx, query, idn).Scan(
		&customer.ID,
		&customer.IDN,
		&customer.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(attribute.String("customer.id", customer.ID))
	return &customer, nil
}
