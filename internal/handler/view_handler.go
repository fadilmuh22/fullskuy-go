package handler

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/middleware"
	"github.com/fadilmuh22/fullskuy/internal/util"
	"github.com/fadilmuh22/fullskuy/internal/view"
)

type viewHandler struct{}

func NewViewHandler() Handler {
	return viewHandler{}
}

func (h viewHandler) HandleRoutes(g *echo.Group) {
	g.Use(middleware.SetAuthStatus) // Use SetAuthStatus for all view routes

	g.GET("/", h.index)
	g.GET("/login", h.login, middleware.RedirectIfAuth)
	g.POST("/login", h.postLogin)
	g.GET("/register", h.register, middleware.RedirectIfAuth)
	g.POST("/register", h.postRegister)
	g.POST("/logout", h.logout, middleware.ViewAuth)

	g.GET("/posts", h.posts)

	cms := g.Group("/cms", middleware.ViewAuth)
	cms.GET("", h.cms)
	cms.GET("/new", h.newPost)
	cms.POST("/new", h.createPost)
	cms.GET("/edit/:id", h.editPost)
	cms.POST("/edit/:id", h.updatePost)
	cms.POST("/delete/:id", h.deletePost)

	g.Static("/static", "static")
}

func (h viewHandler) index(c echo.Context) error {
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	return view.Index(isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) login(c echo.Context) error {
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	return view.Login("", isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) postLogin(c echo.Context) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	user, err := NewAuthHandler().(authHandler).service.Login(c, email, password)
	if err != nil {
		isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
		if he, ok := err.(*echo.HTTPError); ok {
			return view.Login(he.Message.(string), isAuthenticated).Render(c.Request().Context(), c.Response())
		}
		return view.Login(err.Error(), isAuthenticated).Render(c.Request().Context(), c.Response())
	}

	accessToken, err := util.GenerateAccessToken(&user, c)
	if err != nil {
		isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
		return view.Login(err.Error(), isAuthenticated).Render(c.Request().Context(), c.Response())
	}

	c.SetCookie(&http.Cookie{
		Name:     "access-token",
		Value:    accessToken,
		Expires:  time.Now().Add(util.LOGIN_EXPIRATION_DURATION),
		HttpOnly: true,
		Path:     "/",
	})

	return c.Redirect(http.StatusFound, "/cms")
}

func (h viewHandler) logout(c echo.Context) error {
	c.SetCookie(&http.Cookie{
		Name:     "access-token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: true,
		Path:     "/",
	})
	return c.Redirect(http.StatusFound, "/")
}

func (h viewHandler) register(c echo.Context) error {
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	return view.Register("", isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) postRegister(c echo.Context) error {
	name := c.FormValue("name")
	email := c.FormValue("email")
	password := c.FormValue("password")

	user := db.User{
		Name:     name,
		Email:    email,
		Password: password,
		IsAdmin:  false,
	}

	_, err := NewAuthHandler().(authHandler).service.Register(c, user)
	if err != nil {
		isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
		if he, ok := err.(*echo.HTTPError); ok {
			return view.Register(he.Message.(string), isAuthenticated).Render(c.Request().Context(), c.Response())
		}
		return view.Register(err.Error(), isAuthenticated).Render(c.Request().Context(), c.Response())
	}

	return c.Redirect(http.StatusFound, "/login")
}

func (h viewHandler) posts(c echo.Context) error {
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	posts, _ := NewPostHandler().(postHandler).service.FindAll(c)
	return view.Posts(posts, isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) cms(c echo.Context) error {
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	posts, _ := NewPostHandler().(postHandler).service.FindAll(c)
	return view.Cms(posts, isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) newPost(c echo.Context) error {
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	return view.NewPost(isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) createPost(c echo.Context) error {
	title := c.FormValue("title")
	name := c.FormValue("name")
	description := c.FormValue("description")

	auth := c.Get(util.AuthContextKey).(*util.Claims)

	params := db.CreatePostParams{
		Title:       title,
		Name:        name,
		Description: sql.NullString{String: description, Valid: true},
		UserID:      auth.ID,
	}

	_, err := NewPostHandler().(postHandler).service.Create(c, params)
	if err != nil {
		return err
	}

	return c.Redirect(302, "/cms")
}

func (h viewHandler) editPost(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(400, "Invalid ID")
	}
	post, err := NewPostHandler().(postHandler).service.FindById(c, id)
	if err != nil {
		return err
	}
	isAuthenticated := c.Get(middleware.IsAuthenticatedContextKey).(bool)
	return view.EditPost(post, isAuthenticated).Render(c.Request().Context(), c.Response())
}

func (h viewHandler) updatePost(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(400, "Invalid ID")
	}

	title := c.FormValue("title")
	name := c.FormValue("name")
	description := c.FormValue("description")

	params := db.UpdatePostParams{
		ID:          id,
		Title:       title,
		Name:        name,
		Description: sql.NullString{String: description, Valid: true},
	}

	_, err = NewPostHandler().(postHandler).service.Update(c, params)
	if err != nil {
		return err
	}

	return c.Redirect(302, "/cms")
}

func (h viewHandler) deletePost(c echo.Context) error {
	id, err := uuid.FromString(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(400, "Invalid ID")
	}

	err = NewPostHandler().(postHandler).service.Delete(c, id)
	if err != nil {
		return err
	}

	return c.Redirect(302, "/cms")
}

