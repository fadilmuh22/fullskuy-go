package handler

import (
	"database/sql"
	"net/http"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/middleware"
	"github.com/fadilmuh22/fullskuy/internal/service"
	"github.com/fadilmuh22/fullskuy/internal/util"
	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
)

type postHandler struct {
	service service.PostService
}

func NewPostHandler() Handler {
	return postHandler{
		service: service.NewPostService(),
	}
}

type CreatePostRequest struct {
	Title       string `json:"title"`
	Name        string `json:"name"`
	Description string `json:"description"`
	UserID      string `json:"user_id"`
}

func (h postHandler) getAllPost(c echo.Context) error {
	posts, err := h.service.FindAll(c)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success get all post", posts)
}

func (h postHandler) getPost(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	post, err := h.service.FindById(c, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Post not found")
	}

	return util.SendResponse(c, http.StatusOK, true, "Success get post", post)
}

func (h postHandler) createPost(c echo.Context) error {
	var req CreatePostRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	userID, err := uuid.FromString(req.UserID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid User ID")
	}

	params := db.CreatePostParams{
		Title:       req.Title,
		Name:        req.Name,
		Description: sql.NullString{String: req.Description, Valid: true},
		UserID:      userID,
	}

	post, err := h.service.Create(c, params)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success create post", post)
}

func (h postHandler) updatePost(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	var req CreatePostRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	params := db.UpdatePostParams{
		ID:          id,
		Title:       req.Title,
		Name:        req.Name,
		Description: sql.NullString{String: req.Description, Valid: true},
	}

	post, err := h.service.Update(c, params)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success update post", post)
}

func (h postHandler) deletePost(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	err = h.service.Delete(c, id)
	if err != nil {
		return err
	}

	return util.SendResponse(c, http.StatusOK, true, "Success delete post", nil)
}

func (h postHandler) HandleRoutes(g *echo.Group) {
	post := g.Group("/posts")
	{
		post.GET("", h.getAllPost)
		post.GET("/:id", h.getPost)
		post.POST("", h.createPost, middleware.Auth())
		post.PUT("/:id", h.updatePost, middleware.Auth())
		post.DELETE("/:id", h.deletePost, middleware.Auth())
	}
}