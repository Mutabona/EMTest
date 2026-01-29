package handler

import (
	"EMTest/internal/port/http/v1/contracts"
	"EMTest/internal/subscription/errs"
	"EMTest/internal/subscription/service"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *service.SubscriptionService
}

func New(subscriptionService *service.SubscriptionService) *Handler {
	return &Handler{service: subscriptionService}
}

// CreateSubscription godoc
// @Summary Создать подписку
// @Description Создаёт новую подписку.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param body body contracts.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} nil
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /subscriptions [post]
func (h *Handler) CreateSubscription(c echo.Context) error {
	var request contracts.CreateSubscriptionRequest
	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad request")
	}

	err := h.service.CreateSubscription(c.Request().Context(), request)
	if err != nil {
		if errors.Is(err, errs.ErrEmptySubscriptionName) || errors.Is(err, errs.ErrSubscriptionStartAfterEnd) || errors.Is(err, errs.ErrInvalidDateFormat) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
	}
	return c.JSON(http.StatusCreated, nil)
}

// GetSubscriptionByID godoc
// @Summary Получить подписку по ID
// @Description Возвращает данные подписки по ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)" format(uuid)
// @Success 200 {object} contracts.SubscriptionDTO
// @Failure 400 {object} string
// @Failure 404 {object} string
// @Failure 500 {object} string
// @Router /subscriptions/{id} [get]
func (h *Handler) GetSubscriptionByID(c echo.Context) error {
	paramID := c.Param("id")
	id, err := uuid.Parse(paramID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	subscription, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, errs.ErrSubscriptionNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, subscription)
}

// UpdateSubscription godoc
// @Summary Обновить подписку
// @Description Обновляет существующую подписку по ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)" format(uuid)
// @Param body body contracts.UpdateSubscriptionRequest true "Данные для обновления"
// @Success 200 {object} nil
// @Failure 400 {object} string
// @Failure 404 {object} string
// @Failure 409 {object} string
// @Failure 500 {object} string
// @Router /subscriptions/{id} [patch]
func (h *Handler) UpdateSubscription(c echo.Context) error {
	paramID := c.Param("id")
	id, err := uuid.Parse(paramID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	var request contracts.UpdateSubscriptionRequest
	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad request")
	}
	err = h.service.UpdateSubscription(c.Request().Context(), id, request)
	if err != nil {
		if errors.Is(err, errs.ErrSubscriptionNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		}
		if errors.Is(err, errs.ErrInvalidDateFormat) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		if errors.Is(err, errs.ErrSubscriptionStartAfterEnd) {
			return echo.NewHTTPError(http.StatusConflict, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
	}
	return c.JSON(http.StatusOK, nil)
}

// DeleteSubscription godoc
// @Summary Удалить подписку
// @Description Удаляет подписку по ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)" format(uuid)
// @Success 204 {object} nil
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /subscriptions/{id} [delete]
func (h *Handler) DeleteSubscription(c echo.Context) error {
	paramID := c.Param("id")
	id, err := uuid.Parse(paramID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	err = h.service.DeleteSubscription(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
	}
	return c.JSON(http.StatusNoContent, nil)
}

// ListSubscriptions godoc
// @Summary Список подписок
// @Description Возвращает список подписок с пагинацией и фильтрами.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param page query int true "Номер страницы" default(1) minimum(1)
// @Param page_size query int true "Размер страницы" default(10) minimum(1) maximum(100)
// @Param started_after query string false "Дата начала после"
// @Param started_before query string false "Дата начала до"
// @Param ended_after query string false "Дата окончания после"
// @Param ended_before query string false "Дата окончания до"
// @Param price_above query int false "Цена выше"
// @Param price_below query int false "Цена ниже"
// @Param user_id query string false "ID пользователя" format(uuid)
// @Param service_name query string false "Название подписки"
// @Success 200 {array} contracts.SubscriptionPaginatedResponse
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /subscriptions [get]
func (h *Handler) ListSubscriptions(c echo.Context) error {
	var request contracts.ListSubscriptionsQuery
	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad request")
	}

	subs, err := h.service.ListSubscriptions(c.Request().Context(), request)
	if err != nil {
		if errors.Is(err, errs.ErrPageNumberBelowZero) || errors.Is(err, errs.ErrInvalidPageSize) ||
			errors.Is(err, errs.ErrInvalidUserID) || errors.Is(err, errs.ErrInvalidDateFormat) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
	}
	return c.JSON(http.StatusOK, subs)
}

// GetSubscriptionsCost godoc
// @Summary Получение суммарной стоимости подписок с фильтром
// @Description Возвращает суммарную стоимость подписок с фильтрами.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param date_from query string false "Дата начала расчётного периода"
// @Param date_to query string false "Дата конца расчётного периода"
// @Param user_id query string false "ID пользователя" format(uuid)
// @Param service_name query string false "Название подписки"
// @Success 200 {array} int
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /subscriptions/cost [get]
func (h *Handler) GetSubscriptionsCost(c echo.Context) error {
	var request contracts.GetSubscriptionsCostQuery
	if err := c.Bind(&request); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Bad request")
	}

	cost, err := h.service.GetSubscriptionsCost(c.Request().Context(), request)
	if err != nil {
		if errors.Is(err, errs.ErrInvalidUserID) || errors.Is(err, errs.ErrInvalidDateFormat) {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
	}
	return c.JSON(http.StatusOK, cost)
}
