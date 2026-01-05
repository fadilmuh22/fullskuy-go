package service

import (
	"context"

	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/util"
)

type userService struct {
}

func NewUserService() userService {
	return userService{}
}

func (s userService) FindAll(c echo.Context) ([]db.User, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	users, err := queries.ListUsers(context.Background())
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s userService) FindById(c echo.Context, id uuid.UUID) (db.User, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	user, err := queries.GetUser(context.Background(), id)
	if err != nil {
		return user, err
	}

	return user, nil
}

func (s userService) FindByEmail(c echo.Context, email string) (db.User, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	user, err := queries.GetUserByEmail(context.Background(), email)
	if err != nil {
		return user, err
	}

	return user, nil
}

func (s userService) Create(c echo.Context, user db.User) (db.User, error) {
	var err error
	queries := c.Get(util.DBContextKey).(*db.Queries)
	hashedPassword, err := util.HashPassword(user.Password)
	if err != nil {
		return db.User{}, err
	}

	params := db.CreateUserParams{
		ID:       uuid.NewV4(),
		Name:     user.Name,
		Email:    user.Email,
		Password: hashedPassword,
		IsAdmin:  user.IsAdmin,
	}

	newUser, err := queries.CreateUser(context.Background(), params)
	if err != nil {
		return db.User{}, err
	}

	return newUser, nil
}

func (s userService) Update(c echo.Context, user db.User) (db.User, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	params := db.UpdateUserParams{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
		IsAdmin:  user.IsAdmin,
	}
	updatedUser, err := queries.UpdateUser(context.Background(), params)
	if err != nil {
		return db.User{}, err
	}

	return updatedUser, nil
}

func (s userService) Delete(c echo.Context, id uuid.UUID) error {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	err := queries.DeleteUser(context.Background(), id)
	if err != nil {
		return err
	}

	return nil
}
