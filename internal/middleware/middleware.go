package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/util"
)

func DBMiddleware(db *db.Queries) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set(util.DBContextKey, db)
			return next(c)
		}
	}
}

func TransformErrorResponse(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)

		if err != nil {
			if he, ok := err.(*echo.HTTPError); ok {
				return util.SendResponse(c, he.Code, false, he.Message.(string), nil)
			}

			return util.SendResponse(c, http.StatusInternalServerError, false, err.Error(), nil)
		}

		return nil
	}
}
