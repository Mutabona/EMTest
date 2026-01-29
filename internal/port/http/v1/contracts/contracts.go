package contracts

import "github.com/google/uuid"

type CreateSubscriptionRequest struct {
	Name      string    `json:"service_name"`
	Price     uint64    `json:"price"`
	UserID    uuid.UUID `json:"user_id"`
	StartDate string    `json:"start_date"`
	EndDate   *string   `json:"end_date"`
}

type SubscriptionDTO struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Price     uint64    `json:"price"`
	UserID    uuid.UUID `json:"user_id"`
	StartDate string    `json:"start_date"`
	EndDate   *string   `json:"end_date"`
}

type UpdateSubscriptionRequest struct {
	Name    *string `json:"service_name"`
	EndDate *string `json:"end_date"`
}

type PaginationQuery struct {
	Page     uint64 `query:"page"`
	PageSize uint64 `query:"page_size"`
}

type ListSubscriptionsQuery struct {
	PaginationQuery
	UserID        *uuid.UUID `query:"user_id"`
	StartedAfter  *string    `query:"started_after"`
	StartedBefore *string    `query:"started_before"`
	EndedAfter    *string    `query:"ended_after"`
	EndedBefore   *string    `query:"ended_before"`
	PriceAbove    *uint64    `query:"price_above"`
	PriceBelow    *uint64    `query:"price_below"`
	Name          *string    `query:"service_name"`
}

type PaginatedResponse[T any] struct {
	Data    []T    `json:"data"`
	Total   uint64 `json:"total"`
	HasNext bool   `json:"has_next"`
	HasPrev bool   `json:"has_prev"`
}

type SubscriptionPaginatedResponse = PaginatedResponse[SubscriptionDTO]

type GetSubscriptionsCostQuery struct {
	UserID   *uuid.UUID `query:"user_id"`
	DateFrom *string    `query:"date_from"`
	DateTo   *string    `query:"date_to"`
	Name     *string    `query:"service_name"`
}
