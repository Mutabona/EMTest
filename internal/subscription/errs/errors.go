package errs

import "errors"

var (
	ErrEmptySubscriptionName     = errors.New("empty subscription name")
	ErrSubscriptionNotFound      = errors.New("subscription not found")
	ErrSubscriptionStartAfterEnd = errors.New("subscription start after end")
	ErrPageNumberBelowZero       = errors.New("page number must be greater than zero")
	ErrInvalidPageSize           = errors.New("page size must be greater than 0 and lower than 100")
	ErrInvalidUserID             = errors.New("invalid user id")
	ErrInvalidDateFormat         = errors.New("invalid date format")
)
