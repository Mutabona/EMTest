package middleware

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
)

func ErrorMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)
		if err != nil {
			var httpErr *echo.HTTPError
			ok := errors.As(err, &httpErr)
			if ok {
				if httpErr.Code == http.StatusInternalServerError {
					httpErr.Message = "Internal Server Error"
				}
				return httpErr
			}
			return echo.NewHTTPError(http.StatusInternalServerError, "Internal server error")
		}
		return err
	}
}
