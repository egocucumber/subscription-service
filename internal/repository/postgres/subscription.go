package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/egocucumber/subscription-service/internal/domain"
	"github.com/egocucumber/subscription-service/internal/repository"
)

var _ repository.SubscriptionRepository = (*SubscriptionRepo)(nil)

type SubscriptionRepo struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepo(db *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func rowToSubscription(row pgx.Row) (*domain.Subscription, error) {
	var (
		s       domain.Subscription
		endDate *time.Time
	)
	err := row.Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate.Time,
		&endDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scan subscription row: %w", err)
	}
	if endDate != nil {
		s.EndDate = &domain.MonthYear{Time: *endDate}
	}
	return &s, nil
}

func (r *SubscriptionRepo) Create(ctx context.Context, s *domain.Subscription) error {
	const q = `
		INSERT INTO subscriptions
			(id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	var endDate *time.Time
	if s.EndDate != nil {
		t := s.EndDate.Time
		endDate = &t
	}

	_, err := r.db.Exec(ctx, q,
		s.ID, s.ServiceName, s.Price, s.UserID,
		s.StartDate.Time, endDate, s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert subscription: %w", err)
	}
	return nil
}

func (r *SubscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	const q = `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1`

	row := r.db.QueryRow(ctx, q, id)
	return rowToSubscription(row)
}

func (r *SubscriptionRepo) List(ctx context.Context, f domain.ListFilter) ([]*domain.Subscription, int, error) {
	conds := []string{"TRUE"}
	args := []any{}
	idx := 1

	if f.UserID != nil {
		conds = append(conds, fmt.Sprintf("user_id = $%d", idx))
		args = append(args, *f.UserID)
		idx++
	}
	if f.ServiceName != nil {
		conds = append(conds, fmt.Sprintf("service_name ILIKE $%d", idx))
		args = append(args, "%"+*f.ServiceName+"%")
		idx++
	}

	where := strings.Join(conds, " AND ")

	var total int
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM subscriptions WHERE %s", where)
	if err := r.db.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count subscriptions: %w", err)
	}

	offset := (f.Page - 1) * f.PerPage
	listQ := fmt.Sprintf(`
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, where, idx, idx+1)
	args = append(args, f.PerPage, offset)

	rows, err := r.db.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var subs []*domain.Subscription
	for rows.Next() {
		s, err := rowToSubscription(rows)
		if err != nil {
			return nil, 0, err
		}
		subs = append(subs, s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate subscriptions: %w", err)
	}

	return subs, total, nil
}

func (r *SubscriptionRepo) Update(ctx context.Context, s *domain.Subscription) error {
	const q = `
		UPDATE subscriptions
		SET service_name = $2,
		    price        = $3,
		    user_id      = $4,
		    start_date   = $5,
		    end_date     = $6,
		    updated_at   = $7
		WHERE id = $1`

	var endDate *time.Time
	if s.EndDate != nil {
		t := s.EndDate.Time
		endDate = &t
	}

	tag, err := r.db.Exec(ctx, q,
		s.ID, s.ServiceName, s.Price, s.UserID,
		s.StartDate.Time, endDate, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM subscriptions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *SubscriptionRepo) TotalCost(ctx context.Context, f domain.TotalCostFilter) (int64, error) {
	conds := []string{
		"start_date <= $2",
		"(end_date IS NULL OR end_date >= $1)",
	}
	args := []any{f.From.Time, f.To.Time}
	idx := 3

	if f.UserID != nil {
		conds = append(conds, fmt.Sprintf("user_id = $%d", idx))
		args = append(args, *f.UserID)
		idx++
	}
	if f.ServiceName != nil {
		conds = append(conds, fmt.Sprintf("service_name = $%d", idx))
		args = append(args, *f.ServiceName)
		idx++
	}

	where := strings.Join(conds, " AND ")

	q := fmt.Sprintf(`
		SELECT COALESCE(SUM(
			price * GREATEST(0,
				(
					EXTRACT(YEAR  FROM LEAST(COALESCE(end_date, $2::date), $2::date))::int * 12 +
					EXTRACT(MONTH FROM LEAST(COALESCE(end_date, $2::date), $2::date))::int
				) - (
					EXTRACT(YEAR  FROM GREATEST(start_date, $1::date))::int * 12 +
					EXTRACT(MONTH FROM GREATEST(start_date, $1::date))::int
				) + 1
			)
		), 0)::bigint
		FROM subscriptions
		WHERE %s`, where)

	var total int64
	if err := r.db.QueryRow(ctx, q, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("calculate total cost: %w", err)
	}
	return total, nil
}
