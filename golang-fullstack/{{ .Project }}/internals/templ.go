package internals

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
	"github.com/struckchure/golang-fullstack/components/ui/toast"
)

type ContextKey string

var MessageContextKey ContextKey = "messages"
var FieldErrorsContextKey ContextKey = "field_errors"

type Message struct {
	Type toast.Variant
	Body string
}

func Render(ctx echo.Context, cmp templ.Component, extraCtx ...context.Context) error {
	session, err := Sessions(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err)
	}

	ctxWithValues := context.WithValue(ctx.Request().Context(), MessageContextKey, session.Flashes())
	for _, _ctx := range extraCtx {
		ctxWithValues = _ctx
	}

	return cmp.Render(ctxWithValues, ctx.Response())
}
