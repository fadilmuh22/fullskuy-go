package handler

import (
	"net/http"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/middleware"
	"github.com/fadilmuh22/fullskuy/internal/service"
	"github.com/fadilmuh22/fullskuy/internal/util"
	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
)

type userHandler struct {
	service service.UserService
}

func NewUserHandler() Handler {
	return userHandler{
		service: service.NewUserService(),
	}
}

func (h userHandler) getAllUser(c echo.Context) error {
	users, err := h.service.FindAll(c)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success get all user", users)
}

func (h userHandler) getUser(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	user, err := h.service.FindById(c, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "User not found")
	}

	return util.SendResponse(c, http.StatusOK, true, "Success get user", user)
}

func (h userHandler) createUser(c echo.Context) error {
	var user db.User
	c.Bind(&user)

	if err := c.Validate(user); err != nil {
		return err
	}

	newUser, err := h.service.Create(c, user)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success create user", newUser)
}

func (h userHandler) updateUser(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	var user db.User
	c.Bind(&user)
	user.ID = id

	if err := c.Validate(user); err != nil {
		return err
	}

	updatedUser, err := h.service.Update(c, user)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success update user", updatedUser)
}

func (h userHandler) deleteUser(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}
	err = h.service.Delete(c, id)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success delete user", nil)
}

func (h userHandler) HandleRoutes(g *echo.Group) {
	user := g.Group("/users")
	{
		user.GET("", h.getAllUser)
		user.GET("/:id", h.getUser)
		user.POST("", h.createUser, middleware.Auth(), middleware.Admin)
		user.PUT("/:id", h.updateUser, middleware.Auth(), middleware.Admin)
		user.DELETE("/:id", h.deleteUser, middleware.Auth(), middleware.Admin)
	}
}