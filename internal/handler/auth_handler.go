package handler

import (
	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/middleware"
	"github.com/fadilmuh22/fullskuy/internal/service"
	"github.com/fadilmuh22/fullskuy/internal/util"
	"github.com/labstack/echo/v4"
)

type authHandler struct {
	service service.AuthService
}

func NewAuthHandler() Handler {
	return authHandler{
		service: service.NewAuthService(),
	}
}

type LoginRequestBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponseData struct {
	Token string  `json:"token"`
	User  db.User `json:"user"`
}

func (h authHandler) register(c echo.Context) error {
	var user db.User
	c.Bind(&user)

	if err := c.Validate(user); err != nil {
		return err
	}

	user, err := h.service.Register(c, user)
	if err != nil {
		return echo.NewHTTPError(401, err)
	}

	return util.SendResponse(c, 200, true, "Success register", user)
}

func (h authHandler) login(c echo.Context) error {
	var loginRequestBody LoginRequestBody
	c.Bind(&loginRequestBody)

	user, err := h.service.Login(c, loginRequestBody.Email, loginRequestBody.Password)
	if err != nil {
		return echo.NewHTTPError(401, err.Error())
	}

	// generate token
	accessToken, err := util.GenerateAccessToken(&user, c)
	if err != nil {
		return err
	}

	return util.SendResponse(c, 200, true, "Success login", LoginResponseData{
		Token: accessToken,
		User:  user,
	})
}

func (h authHandler) me(c echo.Context) error {
	auth := c.Get(util.AuthContextKey).(*util.Claims)

	return util.SendResponse(c, 200, true, "Success get me", auth.User)
}

func (h authHandler) HandleRoutes(g *echo.Group) {
	auth := g.Group("/auth")
	{
		auth.POST("/login", h.login)
		auth.POST("/register", h.register)
		auth.GET("/me", h.me, middleware.Auth())
	}
}
