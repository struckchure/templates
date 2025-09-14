package todo

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/struckchure/golang-fullstack/components/ui/toast"
	"github.com/struckchure/golang-fullstack/internals"
	"github.com/struckchure/golang-fullstack/pages"
)

type Controller struct {
	server         *echo.Echo
	todoRepository *pages.TodoRepository
}

func (c *Controller) List(ctx echo.Context) error {
	return internals.Render(ctx, page())
}

func (c *Controller) Create(ctx echo.Context) error {
	session, err := internals.Sessions(ctx)
	if err != nil {
		return ctx.String(http.StatusInternalServerError, err.Error())
	}

	var todo pages.Todo
	err = ctx.Bind(&todo)
	if err != nil {
		session.AddFlash(internals.Message{Type: toast.VariantError, Body: err.Error()})
	}

	err = c.todoRepository.Create(todo)
	if err != nil {
		session.AddFlash(internals.Message{Type: toast.VariantError, Body: err.Error()})
	} else {
		ctx.Response().Header().Set("HX-Redirect", "/")
		session.AddFlash(internals.Message{Type: toast.VariantSuccess, Body: "todo has been added successfully"})
	}

	return internals.Render(ctx, page())
}

func (c *Controller) Update(ctx echo.Context) error {
	session, err := internals.Sessions(ctx)
	if err != nil {
		return ctx.String(http.StatusInternalServerError, err.Error())
	}

	var todo pages.Todo
	err = ctx.Bind(&todo)
	if err != nil {
		session.AddFlash(internals.Message{Type: toast.VariantError, Body: err.Error()})
	}

	todo.Completed = ctx.FormValue("completed") != ""

	err = c.todoRepository.Update(todo.Id, todo)
	if err != nil {
		session.AddFlash(internals.Message{Type: toast.VariantError, Body: err.Error()})
	} else {
		ctx.Response().Header().Set("HX-Redirect", "/")
		session.AddFlash(internals.Message{Type: toast.VariantSuccess, Body: "todo has been updated successfully"})
	}

	return internals.Render(ctx, page())
}

func (c *Controller) Register() {
	c.server.GET("/todo", c.List)
	c.server.POST("/todo", c.Create)
	c.server.POST("/todo/:id", c.Update)
}

func NewController(server *echo.Echo, todoRepository *pages.TodoRepository) *Controller {
	return &Controller{server: server, todoRepository: todoRepository}
}
