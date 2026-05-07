package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/egocucumber/subscription-service/internal/domain"
	"github.com/egocucumber/subscription-service/internal/repository"
)

var _ SubscriptionService = (*subscriptionService)(nil)

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(ctx context.Context, req domain.CreateSubscriptionRequest) (*domain.Subscription, error) {
	startDate, err := domain.ParseMonthYear(req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("start_date: %v", err)
	}

	var endDate *domain.MonthYear
	if req.EndDate != "" {
		ed, err := domain.ParseMonthYear(req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("end_date: %v", err)
		}
		if ed.Time.Before(startDate.Time) {
			return nil, domain.ErrEndBeforeStart
		}
		endDate = &ed
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("user_id: invalid UUID: %w", err)
	}

	now := time.Now().UTC()
	sub := &domain.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *subscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) List(ctx context.Context, f domain.ListFilter) (*domain.ListResponse, error) {
	subs, total, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, err
	}
	if subs == nil {
		subs = []*domain.Subscription{}
	}
	return &domain.ListResponse{
		Data:    subs,
		Total:   total,
		Page:    f.Page,
		PerPage: f.PerPage,
	}, nil
}

func (s *subscriptionService) Update(ctx context.Context, id uuid.UUID, req domain.UpdateSubscriptionRequest) (*domain.Subscription, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.ServiceName != nil {
		existing.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		existing.Price = *req.Price
	}
	if req.UserID != nil {
		uid, err := uuid.Parse(*req.UserID)
		if err != nil {
			return nil, fmt.Errorf("user_id: invalid UUID: %w", err)
		}
		existing.UserID = uid
	}
	if req.StartDate != nil {
		sd, err := domain.ParseMonthYear(*req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("start_date: %v", err)
		}
		existing.StartDate = sd
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			existing.EndDate = nil
		} else {
			ed, err := domain.ParseMonthYear(*req.EndDate)
			if err != nil {
				return nil, fmt.Errorf("end_date: %v", err)
			}
			existing.EndDate = &ed
		}
	}

	if existing.EndDate != nil && existing.EndDate.Time.Before(existing.StartDate.Time) {
		return nil, domain.ErrEndBeforeStart
	}

	existing.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *subscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *subscriptionService) TotalCost(ctx context.Context, f domain.TotalCostFilter) (*domain.TotalCostResponse, error) {
	if f.To.Time.Before(f.From.Time) {
		return nil, fmt.Errorf("to must not be before from")
	}

	total, err := s.repo.TotalCost(ctx, f)
	if err != nil {
		return nil, err
	}

	return &domain.TotalCostResponse{
		Total:      int(total),
		Currency:   "RUB",
		PeriodFrom: f.From.Time.Format(domain.MonthYearFormat),
		PeriodTo:   f.To.Time.Format(domain.MonthYearFormat),
	}, nil
}
