package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const MonthYearFormat = "01-2006"

type MonthYear struct {
	time.Time
}

func ParseMonthYear(s string) (MonthYear, error) {
	t, err := time.Parse(MonthYearFormat, s)
	if err != nil {
		return MonthYear{}, fmt.Errorf("invalid date %q: expected MM-YYYY format", s)
	}
	return MonthYear{t}, nil
}

func (m *MonthYear) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	v, err := ParseMonthYear(s)
	if err != nil {
		return err
	}
	*m = v
	return nil
}

func (m MonthYear) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.Time.Format(MonthYearFormat))
}

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   MonthYear  `json:"start_date"`
	EndDate     *MonthYear `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name" validate:"required,min=1,max=255"`
	Price       int    `json:"price"        validate:"required,gt=0"`
	UserID      string `json:"user_id"      validate:"required,uuid"`
	StartDate   string `json:"start_date"   validate:"required"`
	EndDate     string `json:"end_date,omitempty"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name" validate:"omitempty,min=1,max=255"`
	Price       *int    `json:"price"        validate:"omitempty,gt=0"`
	UserID      *string `json:"user_id"      validate:"omitempty,uuid"`
	StartDate   *string `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type ListFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	Page        int
	PerPage     int
}

type TotalCostFilter struct {
	From        MonthYear
	To          MonthYear
	UserID      *uuid.UUID
	ServiceName *string
}

type TotalCostResponse struct {
	Total      int    `json:"total"`
	Currency   string `json:"currency"`
	PeriodFrom string `json:"period_from"`
	PeriodTo   string `json:"period_to"`
}

type ListResponse struct {
	Data    []*Subscription `json:"data"`
	Total   int             `json:"total"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
}
