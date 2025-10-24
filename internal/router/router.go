package router

import (
	"github.com/innovatechsoft/taller-task/internal/handler"
	"github.com/labstack/echo/v4"
)

func NewRouter() *echo.Echo {
	e := echo.New()

	e.POST("/events", handler.HandlePOSTEvents)
	e.GET("/events", handler.HandleGETEvents)
	e.GET("/event/:id", handler.HandleGETEventByID)
	e.GET("/ping", func(c echo.Context) error {
		return c.String(200, "pong")
	})
	return e
}
