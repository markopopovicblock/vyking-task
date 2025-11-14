package handler

import (
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
	_ "vyking-task/docs"
	"vyking-task/internal/domain"

	_ "github.com/swaggo/echo-swagger"
)

type PlayerHandler struct {
	service domain.PlayerService
}

func NewPlayerHandler(e *echo.Echo, service domain.PlayerService) {
	h := &PlayerHandler{service: service}

	players := e.Group("/players")
	{
		players.GET("", h.GetPlayers)
		players.GET("/search/:email", h.GetPlayersByEmail)
		players.GET("/ranked", h.GetRankedPlayers)
		players.GET("/:id", h.GetPlayerByID)
		players.POST("", h.CreatePlayer)
		players.DELETE("/:id", h.DeletePlayer)
	}
}

// GetPlayers godoc
// @Summary      Show all players
// @Description  get players
// @Tags         Players
// @Accept       json
// @Produce      json
// @Param        page      query     int     false  "Page number"  default(1)
// @Param        per_page  query     int     false  "Players per page"  default(25)
// @Success      200  {object}  []domain.Player
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /players [get]
func (h *PlayerHandler) GetPlayers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 25
	}

	players, err := h.service.GetPlayers(page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, players)
}

// GetPlayerByID godoc
// @Summary      Show a player
// @Description  get player by ID
// @Tags         Players
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Player ID"
// @Success      200  {object}  domain.Player
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /players/{id} [get]
func (h *PlayerHandler) GetPlayerByID(c echo.Context) error {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	player, err := h.service.GetPlayerByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if player == nil {
		return echo.NewHTTPError(http.StatusNotFound, "player not found")
	}
	return c.JSON(http.StatusOK, player)
}

// GetPlayersByEmail godoc
// @Summary      Show a player
// @Description  get player by email
// @Tags         Players
// @Accept       json
// @Produce      json
// @Param        email   path      string  true  "Player Email"
// @Success      200  {object}  domain.Player
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /players/search/{email} [get]
func (h *PlayerHandler) GetPlayersByEmail(c echo.Context) error {
	email := c.Param("email")
	player, err := h.service.GetPlayerByEmail(email)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, player)
}

// CreatePlayer  godoc
// @Summary      Create a player
// @Description  Add a player
// @Tags         Players
// @Accept       json
// @Produce      json
// @Param        player  body      domain.Player  true  "Player data"
// @Success      200  {object}  domain.Player
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /players [post]
func (h *PlayerHandler) CreatePlayer(c echo.Context) error {
	var player domain.Player
	if err := c.Bind(&player); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request payload")
	}

	if err := h.service.AddPlayer(&player); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, player)
}

// DeletePlayer godoc
// @Summary      Remove a player
// @Description  remove a player by id
// @Tags         Players
// @Accept       json
// @Param        id   path      int  true  "Player ID"
// @Success      204  "No Content"
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /players/{id} [delete]
func (h *PlayerHandler) DeletePlayer(c echo.Context) error {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.service.DeletePlayer(id); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

// GetRankedPlayers godoc
// @Summary      Show player ranks
// @Description  get players ranks
// @Tags         Players
// @Accept       json
// @Produce      json
// @Param        page      query     int     false  "Page number"  default(1)
// @Param        per_page  query     int     false  "Player Ranks per page"  default(10)
// @Success      200  {object}  []domain.PlayerRank
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /players/ranked [get]
func (h *PlayerHandler) GetRankedPlayers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}
	players, err := h.service.GetRankedPlayers(page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, players)
}
