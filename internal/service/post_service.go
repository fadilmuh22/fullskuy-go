package service

import (
	"context"

	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/util"
)

type PostService struct {
}

func NewPostService() PostService {
	return PostService{}
}

func (s PostService) FindAll(c echo.Context) ([]db.Post, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	posts, err := queries.ListPosts(context.Background())
	if err != nil {
		return nil, err
	}

	return posts, nil
}

func (s PostService) FindById(c echo.Context, id uuid.UUID) (db.Post, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	post, err := queries.GetPost(context.Background(), id)
	if err != nil {
		return post, err
	}

	return post, nil
}

func (s PostService) Create(c echo.Context, params db.CreatePostParams) (db.Post, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	params.ID = uuid.NewV4()
	post, err := queries.CreatePost(context.Background(), params)
	if err != nil {
		return post, err
	}

	return post, nil
}

func (s PostService) Update(c echo.Context, params db.UpdatePostParams) (db.Post, error) {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	post, err := queries.UpdatePost(context.Background(), params)
	if err != nil {
		return post, err
	}

	return post, nil
}

func (s PostService) Delete(c echo.Context, id uuid.UUID) error {
	queries := c.Get(util.DBContextKey).(*db.Queries)
	err := queries.DeletePost(context.Background(), id)
	if err != nil {
		return err
	}

	return nil
}
