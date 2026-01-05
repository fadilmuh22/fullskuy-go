package internal

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/viper"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/handler"
	"github.com/fadilmuh22/fullskuy/internal/middleware"
	"github.com/fadilmuh22/fullskuy/internal/util"
)

func runServer(e *echo.Echo) {
	go func() {
		err := e.Start(fmt.Sprintf(":%d", viper.GetInt("PORT")))

		if err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server, ", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}

}

func StartServer() {
	e := echo.New()

	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())

	if viper.GetString("ENV") == "production" {
		e.Use(echomiddleware.Secure())
		e.Use(echomiddleware.HTTPSRedirect())
		e.Use(echomiddleware.HTTPSWWWRedirect())
	}

	sqlDb, err := sql.Open("sqlite3", "./fullskuy.db")
	if err != nil {
		e.Logger.Fatal(err)
	}

	queries := db.New(sqlDb)

	e.Use(middleware.DBMiddleware(queries))
	e.Use(middleware.TransformErrorResponse)

	e.Validator, err = util.NewCustomValidator()
	if err != nil {
		e.Logger.Fatal(err)
	}

	api := e.Group("/api")
	handler.NewAuthHandler().HandleRoutes(api)
	handler.NewUserHandler().HandleRoutes(api)
	handler.NewPostHandler().HandleRoutes(api)
	handler.NewStaticHandler().HandleRoutes(api)

	view := e.Group("")
	handler.NewViewHandler().HandleRoutes(view)

	runServer(e)
}

