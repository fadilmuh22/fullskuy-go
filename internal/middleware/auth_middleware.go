package middleware

import (
	"context"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/util"
)

const IsAuthenticatedContextKey = "__isAuthenticated"

func Auth() echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(util.Claims)
		},
		SigningKey:  []byte(util.GetJWTSecret()),
		TokenLookup: "header:Authorization",
		ContextKey:  util.JWTContextKey,
		SuccessHandler: func(c echo.Context) {
			user := c.Get(util.JWTContextKey).(*jwt.Token)
			claims := user.Claims.(*util.Claims)
			c.Set(util.AuthContextKey, claims)
			c.Set(IsAuthenticatedContextKey, true)
		},
	})
}

func SetAuthStatus(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		cookie, err := c.Cookie("access-token")
		if err != nil {
			c.Set(IsAuthenticatedContextKey, false)
			return next(c)
		}

		tokenString := cookie.Value
		claims := new(util.Claims)
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(util.GetJWTSecret()), nil
		})

		if err == nil && token.Valid {
			c.Set(IsAuthenticatedContextKey, true)
			c.Set(util.AuthContextKey, claims)
		} else {
			c.Set(IsAuthenticatedContextKey, false)
		}
		return next(c)
	}
}

func ViewAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		isAuthenticated := c.Get(IsAuthenticatedContextKey).(bool)
		if !isAuthenticated {
			return c.Redirect(http.StatusFound, "/login")
		}
		return next(c)
	}
}

func RedirectIfAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		isAuthenticated := c.Get(IsAuthenticatedContextKey).(bool)
		if isAuthenticated {
			return c.Redirect(http.StatusFound, "/cms")
		}
		return next(c)
	}
}

func Admin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		auth := c.Get(util.AuthContextKey).(*util.Claims)

		if !auth.IsAdmin {
			return echo.NewHTTPError(http.StatusUnauthorized, "Unauthorized")
		}

		return next(c)
	}
}

func PostAuthor(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		auth := c.Get(util.AuthContextKey).(*util.Claims)
		queries := c.Get(util.DBContextKey).(*db.Queries)

		postIDStr := c.Param("id")
		postID, err := uuid.FromString(postIDStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid post ID")
		}

		post, err := queries.GetPost(context.Background(), postID)
		if err != nil {
			return echo.NewHTTPError(http.StatusNotFound, "Post not found")
		}

		if !auth.IsAdmin && auth.ID != post.UserID {
			return echo.NewHTTPError(http.StatusUnauthorized, "Unauthorized")
		}

		return next(c)
	}
}

