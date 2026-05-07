package service

import (
	"context"

	"github.com/egocucumber/subscription-service/internal/domain"
	"github.com/google/uuid"
)

type SubscriptionService interface {
	Create(ctx context.Context, req domain.CreateSubscriptionRequest) (*domain.Subscription, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	List(ctx context.Context, f domain.ListFilter) (*domain.ListResponse, error)
	Update(ctx context.Context, id uuid.UUID, req domain.UpdateSubscriptionRequest) (*domain.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	TotalCost(ctx context.Context, f domain.TotalCostFilter) (*domain.TotalCostResponse, error)
}
