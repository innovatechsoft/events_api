package handler

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/innovatechsoft/taller-task/internal/models"
	"github.com/innovatechsoft/taller-task/internal/repository"
	"github.com/labstack/echo/v4"
)

var (
	db, _ = repository.ConnectToDB()
)

func HandlePOSTEvents(c echo.Context) error {
	event := models.Event{}
	err := c.Bind(&event)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	eve := models.NewEvent(event.Title, event.Description, event.StartTime, event.EndTime)
	err = repository.InsertEvent(db, *eve)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to insert event"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "event created successfully"})
}

func HandleGETEvents(c echo.Context) error {
	events, err := repository.GetAllEvents(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to retrieve events"})
	}
	return c.JSON(http.StatusOK, events)
}

func HandleGETEventByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "id query param is required"})
	}

	uid, err := uuid.Parse(id)
	fmt.Println(uid)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid uuid format"})
	}

	eve, err := repository.GetEventByID(db, uid)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to retrieve events"})
	}
	return c.JSON(http.StatusOK, eve)
}
