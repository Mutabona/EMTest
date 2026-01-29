package infra

import (
	"EMTest/internal/port/http/v1/contracts"
	"EMTest/internal/subscription/domain"
	"EMTest/internal/subscription/errs"
	"EMTest/internal/subscription/service"
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepo struct {
	db *pgxpool.Pool
}

var _ service.SubscriptionRepository = (*SubscriptionRepo)(nil)

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) CreateSubscriptionTx(ctx context.Context, sub *domain.Subscription) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	commit := false
	defer func() {
		if !commit {
			_ = tx.Rollback(ctx)
		}
	}()

	_, err = tx.Exec(ctx, `INSERT INTO subscriptions(id, userID, subscription_name, price, start_date, end_date, createdAt, deleted, deletedAt) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, sub.ID(), sub.UserID(), sub.Name(), sub.Price(), sub.StartDate(), sub.EndDate(), sub.CreatedAt(), sub.Deleted(), sub.DeletedAt())
	if err != nil {
		return err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return err
	}
	commit = true
	return nil
}

func (r *SubscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	var userID uuid.UUID
	var name string
	var price uint64
	var startDate time.Time
	var endDate *time.Time
	var createdAt time.Time
	var deletedAt *time.Time
	var deleted bool
	err := r.db.QueryRow(ctx, `SELECT userID, subscription_name, price, start_date, end_date, createdAt, deleted, deletedAt FROM subscriptions WHERE id = $1 AND deleted = false`, id).
		Scan(&userID, &name, &price, &startDate, &endDate, &createdAt, &deleted, &deletedAt)
	if err != nil {
		return nil, err
	}
	subscription, err := domain.NewSubscription(id, userID, name, price, startDate, createdAt, endDate, deletedAt, deleted)
	if err != nil {
		return nil, err
	}
	return subscription, nil
}

func (r *SubscriptionRepo) UpdateSubscriptionTx(ctx context.Context, id uuid.UUID, request contracts.UpdateSubscriptionRequest) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	commit := false
	defer func() {
		if !commit {
			_ = tx.Rollback(ctx)
		}
	}()

	qb := squirrel.Update("subscriptions").PlaceholderFormat(squirrel.Dollar).Where(squirrel.Eq{"deleted": false}).Where(squirrel.Eq{"id": id})
	if request.Name != nil {
		qb = qb.Set("subscription_name", *request.Name)
	}
	if request.EndDate != nil {
		qb = qb.Set("end_date", *request.EndDate)
	}

	sql, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := tx.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return errs.ErrSubscriptionNotFound
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}
	commit = true
	return nil
}

func (r *SubscriptionRepo) DeleteSubscriptionTx(ctx context.Context, id uuid.UUID, deletedAt time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	commit := false
	defer func() {
		if !commit {
			_ = tx.Rollback(ctx)
		}
	}()

	_, err = tx.Exec(ctx, `UPDATE subscriptions SET deletedAt = $1, deleted = true WHERE id = $2`, deletedAt, id)
	if err != nil {
		return err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return err
	}
	commit = true
	return nil
}

func (r *SubscriptionRepo) ListSubscriptions(ctx context.Context, req contracts.ListSubscriptionsQuery) ([]domain.Subscription, uint64, error) {
	offset := (req.Page - 1) * req.PageSize
	limit := req.PageSize
	qb := squirrel.Select("id", "userID", "subscription_name", "price", "start_date", "end_date", "createdAt", "deletedAt", "deleted").
		From("subscriptions").
		Where(squirrel.Eq{"deleted": false}).PlaceholderFormat(squirrel.Dollar)

	totalQb := squirrel.Select("count(*) as total").From("subscriptions").Where(squirrel.Eq{"deleted": false}).PlaceholderFormat(squirrel.Dollar)
	if req.StartedAfter != nil {
		qb = qb.Where(squirrel.GtOrEq{"start_date": *req.StartedAfter})
		totalQb = totalQb.Where(squirrel.GtOrEq{"start_date": *req.StartedAfter})
	}

	if req.StartedBefore != nil {
		qb = qb.Where(squirrel.LtOrEq{"start_date": *req.StartedBefore})
		totalQb = totalQb.Where(squirrel.LtOrEq{"start_date": *req.StartedBefore})
	}

	if req.EndedAfter != nil {
		qb = qb.Where(squirrel.Or{squirrel.GtOrEq{"end_date": *req.EndedAfter}, squirrel.Expr("end_date is NULL")})
		totalQb = totalQb.Where(squirrel.Or{squirrel.GtOrEq{"end_date": *req.EndedAfter}, squirrel.Expr("end_date is NULL")})
	}

	if req.EndedBefore != nil {
		qb = qb.Where(squirrel.LtOrEq{"end_date": *req.EndedBefore})
		totalQb = totalQb.Where(squirrel.LtOrEq{"end_date": *req.EndedBefore})
	}

	if req.PriceAbove != nil {
		qb = qb.Where(squirrel.GtOrEq{"price": *req.PriceAbove})
		totalQb = totalQb.Where(squirrel.GtOrEq{"price": *req.PriceAbove})
	}

	if req.PriceBelow != nil {
		qb = qb.Where(squirrel.LtOrEq{"price": *req.PriceBelow})
		totalQb = totalQb.Where(squirrel.LtOrEq{"price": *req.PriceBelow})
	}

	if req.UserID != nil {
		totalQb = totalQb.Where(squirrel.Eq{"userID": *req.UserID})
		qb = qb.Where(squirrel.Eq{"userID": *req.UserID})
	}

	if req.Name != nil {
		qb = qb.Where(squirrel.Eq{"subscription_name": *req.Name})
		totalQb = totalQb.Where(squirrel.Eq{"subscription_name": *req.Name})
	}

	qb = qb.OrderBy("createdAt DESC").Limit(limit).Offset(offset)
	sql, args, err := qb.ToSql()
	if err != nil {
		return nil, 0, err
	}

	var total uint64
	totalSql, totalArgs, err := totalQb.ToSql()
	if err != nil {
		return nil, 0, err
	}

	err = r.db.QueryRow(ctx, totalSql, totalArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	subscriptions := make([]domain.Subscription, 0)

	for rows.Next() {
		var id uuid.UUID
		var userID uuid.UUID
		var name string
		var price uint64
		var startDate time.Time
		var endDate *time.Time
		var createdAt time.Time
		var deletedAt *time.Time
		var deleted bool
		err = rows.Scan(&id, &userID, &name, &price, &startDate, &endDate, &createdAt, &deletedAt, &deleted)
		if err != nil {
			return nil, 0, err
		}
		sub, err := domain.NewSubscription(id, userID, name, price, startDate, createdAt, endDate, deletedAt, deleted)
		if err != nil {
			return nil, 0, err
		}
		subscriptions = append(subscriptions, *sub)
	}

	return subscriptions, total, nil
}
