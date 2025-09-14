package index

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
	session, err := internals.Sessions(ctx)
	if err != nil {
		return ctx.String(http.StatusInternalServerError, err.Error())
	}

	todos, err := c.todoRepository.List()
	if err != nil {
		session.AddFlash(internals.Message{
			Type: toast.VariantError,
			Body: err.Error(),
		})
	}

	return internals.Render(ctx, page(todos))
}

func (c *Controller) Register() {
	c.server.GET("/", c.List)
}

func NewController(server *echo.Echo, todoRepository *pages.TodoRepository) *Controller {
	return &Controller{server: server, todoRepository: todoRepository}
}
