package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/struckchure/golang-fullstack/pages"
	"github.com/struckchure/golang-fullstack/pages/index"
	"github.com/struckchure/golang-fullstack/pages/todo"
)

func main() {
	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.RemoveTrailingSlash())
	e.Use(session.Middleware(sessions.NewCookieStore([]byte("secret"))))
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${method} ${uri} ${status} - ${latency_human}\n",
	}))
	assets := e.Group("assets")
	assets.Use(middleware.Static(filepath.Join("assets")))

	todoRepository := pages.NewTodoRepository()

	index.NewController(e, todoRepository).Register()
	todo.NewController(e, todoRepository).Register()

	e.Logger.Fatal(e.Start(fmt.Sprintf(":%s", os.Getenv("PORT"))))
}
