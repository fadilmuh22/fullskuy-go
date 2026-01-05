package service

import (
	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/model"
	"github.com/fadilmuh22/fullskuy/internal/util"
	"github.com/labstack/echo/v4"
)

type AuthService struct {
	UserService
}

func NewAuthService() AuthService {
	return AuthService{
		UserService: NewUserService(),
	}
}

func (s AuthService) Register(c echo.Context, user db.User) (db.User, error) {
	user, err := s.Create(c, user)
	if err != nil {
		return user, err
	}

	return user, nil
}

func (s AuthService) Login(c echo.Context, email, password string) (db.User, error) {
	user, err := s.FindByEmail(c, email)
	if err != nil {
		return user, echo.NewHTTPError(401, model.NewErrorMessage("Email is not registered"))
	}

	err = util.ComparePassword(user.Password, password)
	if err != nil {
		return user, echo.NewHTTPError(401, model.NewErrorMessage("Password is incorrect"))
	}

	return user, nil
}
