package service

import (
	"EMTest/internal/port/http/v1/contracts"
	"EMTest/internal/subscription/domain"
	"EMTest/internal/subscription/errs"
	"EMTest/pkg/logger"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

const DateLayout = "01-2006"
const MinPageSize = 1
const MaxPageSize = 100
const MaxBatchSize = 10000

type SubscriptionRepository interface {
	CreateSubscriptionTx(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	UpdateSubscriptionTx(ctx context.Context, id uuid.UUID, request contracts.UpdateSubscriptionRequest) error
	DeleteSubscriptionTx(ctx context.Context, id uuid.UUID, deletedAt time.Time) error
	ListSubscriptions(ctx context.Context, req contracts.ListSubscriptionsQuery) ([]domain.Subscription, uint64, error)
}

type SubscriptionService struct {
	logger     *logger.Logger
	repository SubscriptionRepository
}

func NewSubscriptionService(repository SubscriptionRepository, logger *logger.Logger) *SubscriptionService {
	return &SubscriptionService{logger: logger, repository: repository}
}

func (s *SubscriptionService) CreateSubscription(ctx context.Context, request contracts.CreateSubscriptionRequest) error {
	id, err := uuid.NewUUID()
	if err != nil {
		s.logger.Error(ctx, "Failed to create subscription", zap.Error(err), zap.Any("request", request))
		return err
	}

	startDate, err := time.Parse(DateLayout, request.StartDate)
	if err != nil {
		s.logger.Error(ctx, "Failed to create subscription", zap.Error(err), zap.Any("request", request))
		return errs.ErrInvalidDateFormat
	}
	startDate = time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	var endDate *time.Time
	if request.EndDate != nil {
		reqEndDate, err := time.Parse(DateLayout, *request.EndDate)
		if err != nil {
			s.logger.Error(ctx, "Failed to create subscription", zap.Error(err), zap.Any("request", request))
			return errs.ErrInvalidDateFormat
		}
		reqEndDate = time.Date(reqEndDate.Year(), reqEndDate.Month(), 1, 0, 0, 0, 0, time.UTC)
		endDate = &reqEndDate
	}

	createdAt := time.Now().UTC()

	subscription, err := domain.NewSubscription(id, request.UserID, request.Name, request.Price, startDate, createdAt, endDate, nil, false)
	if err != nil {
		s.logger.Error(ctx, "Failed to create subscription", zap.Error(err), zap.Any("request", request))
		return err
	}
	err = s.repository.CreateSubscriptionTx(ctx, subscription)
	if err != nil {
		s.logger.Error(ctx, "Failed to create subscription", zap.Error(err), zap.Any("request", request))
		return err
	}

	s.logger.Info(ctx, "Subscription created successfully", zap.Any("subscription", subscription))
	return nil
}
func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*contracts.SubscriptionDTO, error) {
	subscription, err := s.repository.GetByID(ctx, id)
	if err != nil {
		s.logger.Error(ctx, "Failed to get subscription", zap.Error(err), zap.String("id", id.String()))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrSubscriptionNotFound
		}
		return nil, err
	}
	startDate := subscription.StartDate().Format(DateLayout)
	var endDate *string
	if subscription.EndDate() != nil {
		endDateStr := subscription.EndDate().Format(DateLayout)
		endDate = &endDateStr
	}

	response := contracts.SubscriptionDTO{ID: subscription.ID(), Name: subscription.Name(), Price: subscription.Price(), UserID: subscription.UserID(), StartDate: startDate, EndDate: endDate}
	s.logger.Info(ctx, "Subscription retrieved successfully", zap.Any("subscription", response))
	return &response, nil
}

func (s *SubscriptionService) UpdateSubscription(ctx context.Context, id uuid.UUID, request contracts.UpdateSubscriptionRequest) error {
	subscription, err := s.repository.GetByID(ctx, id)
	if err != nil {
		s.logger.Error(ctx, "Failed to get subscription", zap.Error(err), zap.String("id", id.String()))
		if errors.Is(err, pgx.ErrNoRows) {
			return errs.ErrSubscriptionNotFound
		}
		return err
	}

	if request.EndDate != nil {
		endDate, err := time.Parse(DateLayout, *request.EndDate)
		if err != nil {
			s.logger.Error(ctx, "Failed to update subscription", zap.Any("request", request), zap.Error(err))
			return errs.ErrInvalidDateFormat
		}
		endedAfterStr := endDate.Format(time.DateOnly)
		request.EndDate = &endedAfterStr
		if subscription.StartDate().After(endDate) {
			s.logger.Error(ctx, "Failed to update subscription", zap.Any("request", request), zap.Error(err))
			return errs.ErrSubscriptionStartAfterEnd
		}
	}

	err = s.repository.UpdateSubscriptionTx(ctx, id, request)
	if err != nil {
		s.logger.Error(ctx, "Failed to update subscription", zap.Error(err), zap.Any("request", request))
		return err
	}
	s.logger.Info(ctx, "Subscription updated successfully", zap.Any("request", request))
	return nil
}

func (s *SubscriptionService) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	deletedAt := time.Now().UTC()
	err := s.repository.DeleteSubscriptionTx(ctx, id, deletedAt)
	if err != nil {
		s.logger.Error(ctx, "Failed to delete subscription", zap.Error(err), zap.Any("id", id))
		return err
	}
	s.logger.Info(ctx, "Subscription deleted successfully", zap.Any("id", id))
	return nil
}

func (s *SubscriptionService) ListSubscriptions(ctx context.Context, request contracts.ListSubscriptionsQuery) (*contracts.SubscriptionPaginatedResponse, error) {
	if request.Page < 1 {
		s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(errs.ErrPageNumberBelowZero))
		return nil, errs.ErrPageNumberBelowZero
	}

	if request.PageSize < MinPageSize || request.PageSize > MaxPageSize {
		s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(errs.ErrInvalidPageSize))
		return nil, errs.ErrInvalidPageSize
	}

	if request.UserID != nil {
		err := uuid.Validate(request.UserID.String())
		if err != nil {
			s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(err))
			return nil, errs.ErrInvalidUserID
		}
	}

	if request.EndedAfter != nil {
		endedAfter, err := time.Parse(DateLayout, *request.EndedAfter)
		if err != nil {
			s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(err))
			return nil, errs.ErrInvalidDateFormat
		}
		endedAfterStr := endedAfter.Format(time.DateOnly)
		request.EndedAfter = &endedAfterStr
	}

	if request.EndedBefore != nil {
		endedBefore, err := time.Parse(DateLayout, *request.EndedBefore)
		if err != nil {
			s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(err))
			return nil, errs.ErrInvalidDateFormat
		}
		endedBeforeStr := endedBefore.Format(time.DateOnly)
		request.EndedBefore = &endedBeforeStr
	}

	if request.StartedAfter != nil {
		startedAfter, err := time.Parse(DateLayout, *request.StartedAfter)
		if err != nil {
			s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(err))
			return nil, errs.ErrInvalidDateFormat
		}
		startedAfterStr := startedAfter.Format(time.DateOnly)
		request.StartedAfter = &startedAfterStr
	}

	if request.StartedBefore != nil {
		startedBefore, err := time.Parse(DateLayout, *request.StartedBefore)
		if err != nil {
			s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(err))
			return nil, errs.ErrInvalidDateFormat
		}
		startedBeforeStr := startedBefore.Format(time.DateOnly)
		request.StartedBefore = &startedBeforeStr
	}

	subscriptions, total, err := s.repository.ListSubscriptions(ctx, request)
	if err != nil {
		s.logger.Error(ctx, "Failed to list subscriptions", zap.Any("request", request), zap.Error(err))
		return nil, err
	}

	response := contracts.PaginatedResponse[contracts.SubscriptionDTO]{
		Total:   total,
		HasNext: request.Page*request.PageSize < total,
		HasPrev: request.Page > 1 && total != 0,
		Data:    make([]contracts.SubscriptionDTO, len(subscriptions)),
	}

	for i := range subscriptions {
		response.Data[i].ID = subscriptions[i].ID()
		response.Data[i].Name = subscriptions[i].Name()
		response.Data[i].Price = subscriptions[i].Price()
		response.Data[i].UserID = subscriptions[i].UserID()
		response.Data[i].StartDate = subscriptions[i].StartDate().Format(DateLayout)
		var endDate *string
		if subscriptions[i].EndDate() != nil {
			endDateStr := subscriptions[i].EndDate().Format(DateLayout)
			endDate = &endDateStr
		}
		response.Data[i].EndDate = endDate
	}

	s.logger.Info(ctx, "Subscriptions retrieved successfully", zap.Any("response", response))
	return &response, nil
}

func (s *SubscriptionService) GetSubscriptionsCost(ctx context.Context, request contracts.GetSubscriptionsCostQuery) (uint64, error) {
	var listRequest contracts.ListSubscriptionsQuery
	listRequest.Page = 1
	listRequest.PageSize = MaxBatchSize
	if request.UserID != nil {
		err := uuid.Validate(request.UserID.String())
		if err != nil {
			s.logger.Error(ctx, "Failed to get subscriptions cost", zap.Any("request", request), zap.Error(err))
			return 0, errs.ErrInvalidUserID
		}
		listRequest.UserID = request.UserID
	}

	if request.Name != nil {
		listRequest.Name = request.Name
	}

	var reqDateFrom, reqDateTo time.Time
	var err error
	if request.DateFrom != nil {
		reqDateFrom, err = time.Parse(DateLayout, *request.DateFrom)
		if err != nil {
			s.logger.Error(ctx, "Failed to get subscriptions cost", zap.Any("request", request), zap.Error(err))
			return 0, errs.ErrInvalidDateFormat
		}
		dateFromStr := reqDateFrom.Format(time.DateOnly)
		request.DateFrom = &dateFromStr
		listRequest.EndedAfter = request.DateFrom
	}

	if request.DateTo != nil {
		reqDateTo, err = time.Parse(DateLayout, *request.DateTo)
		if err != nil {
			s.logger.Error(ctx, "Failed to get subscriptions cost", zap.Any("request", request), zap.Error(err))
			return 0, errs.ErrInvalidDateFormat
		}
		dateToStr := reqDateTo.Format(time.DateOnly)
		request.DateTo = &dateToStr
		listRequest.StartedBefore = request.DateTo
	}

	subscriptions, total, err := s.repository.ListSubscriptions(ctx, listRequest)
	if err != nil {
		s.logger.Error(ctx, "Failed to get subscriptions cost", zap.Any("request", request), zap.Error(err))
		return 0, err
	}

	var sum uint64 = 0
	var processed uint64
	for processed < total {
		for i := range subscriptions {
			dateFrom := subscriptions[i].StartDate()
			if request.DateFrom != nil {
				if dateFrom.Before(reqDateFrom) {
					dateFrom = reqDateFrom
				}
			}

			dateTo := time.Now()
			if subscriptions[i].EndDate() != nil {
				dateTo = *subscriptions[i].EndDate()
			}

			if request.DateTo != nil {
				if dateTo.After(reqDateTo) {
					dateTo = reqDateTo
				}
			}

			years := dateTo.Year() - dateFrom.Year()
			months := dateTo.Month() - dateFrom.Month()
			sum += (uint64(years)*12 + uint64(months)) * subscriptions[i].Price()
			processed++
		}
		listRequest.Page++
		subscriptions, total, err = s.repository.ListSubscriptions(ctx, listRequest)
		if err != nil {
			s.logger.Error(ctx, "Failed to get subscriptions cost", zap.Any("request", request), zap.Error(err))
			return 0, err
		}
	}
	return sum, err
}
