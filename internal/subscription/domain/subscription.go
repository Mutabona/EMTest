package domain

import (
	"EMTest/internal/subscription/errs"
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	id        uuid.UUID
	userID    uuid.UUID
	name      string
	price     uint64
	startDate time.Time
	endDate   *time.Time
	createdAt time.Time
	deletedAt *time.Time
	deleted   bool
}

func NewSubscription(id, userID uuid.UUID, name string, price uint64, startDate, createdAt time.Time, endDate, deletedAt *time.Time, deleted bool) (*Subscription, error) {
	if name == "" {
		return nil, errs.ErrEmptySubscriptionName
	}
	if endDate != nil && startDate.After(*endDate) {
		return nil, errs.ErrSubscriptionStartAfterEnd
	}
	return &Subscription{id: id, userID: userID, name: name, price: price, startDate: startDate, endDate: endDate, createdAt: createdAt, deleted: deleted, deletedAt: deletedAt}, nil
}

func (s *Subscription) ID() uuid.UUID {
	return s.id
}

func (s *Subscription) UserID() uuid.UUID {
	return s.userID
}

func (s *Subscription) Name() string {
	return s.name
}

func (s *Subscription) Price() uint64 {
	return s.price
}

func (s *Subscription) StartDate() time.Time {
	return s.startDate
}

func (s *Subscription) EndDate() *time.Time {
	return s.endDate
}

func (s *Subscription) Deleted() bool {
	return s.deleted
}

func (s *Subscription) CreatedAt() time.Time {
	return s.createdAt
}

func (s *Subscription) DeletedAt() *time.Time {
	return s.deletedAt
}
