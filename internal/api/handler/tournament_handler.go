package handler

import (
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
	"vyking-task/internal/domain"
)

type TournamentHandler struct {
	service domain.TournamentService
}

func NewTournamentHandler(e *echo.Echo, service domain.TournamentService) {
	h := &TournamentHandler{service: service}

	tournaments := e.Group("/tournaments")
	{
		tournaments.GET("", h.GetTournaments)
		tournaments.GET("/:id", h.GetTournamentByID)
		tournaments.POST("", h.CreateTournament)
		tournaments.POST("/finish/:id", h.FinishTournamentByID)
	}
}

// GetTournaments godoc
// @Summary      Show all tournaments
// @Description  get tournaments
// @Tags         Tournaments
// @Accept       json
// @Produce      json
// @Param        page      query     int     false  "Page number"  default(1)
// @Param        per_page  query     int     false  "Tournaments per page"  default(10)
// @Success      200  {object}  []domain.Tournament
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /tournaments [get]
func (h *TournamentHandler) GetTournaments(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}

	tournaments, err := h.service.GetTournaments(page, perPage)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, tournaments)
}

// GetTournamentByID godoc
// @Summary      Show a tournament
// @Description  get tournament by ID
// @Tags         Tournaments
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Tournament ID"
// @Success      200  {object}  domain.Tournament
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /tournaments/{id} [get]
func (h *TournamentHandler) GetTournamentByID(c echo.Context) error {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	tournament, err := h.service.GetTournamentByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if tournament == nil {
		return echo.NewHTTPError(http.StatusNotFound, "tournament not found")
	}
	return c.JSON(http.StatusOK, tournament)
}

// CreateTournament  godoc
// @Summary      Create a tournament
// @Description  Add a tournament
// @Tags         Tournaments
// @Accept       json
// @Produce      json
// @Param        tournament  body      domain.Tournament  true  "Tournament data"
// @Success      200  {object}  domain.Tournament
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /tournaments [post]
func (h *TournamentHandler) CreateTournament(c echo.Context) error {
	var tournament domain.Tournament
	if err := c.Bind(&tournament); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid JSON")
	}

	if err := h.service.AddTournament(&tournament); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, tournament)
}

// FinishTournamentByID  godoc
// @Summary      Finish a tournament by ID
// @Description  Finish a tournament
// @Tags         Tournaments
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Tournament ID"
// @Success      200  {object}  domain.Tournament
// @Failure      400  {object}  middleware.Error
// @Failure      404  {object}  middleware.Error
// @Failure      500  {object}  middleware.Error
// @Router       /tournaments/finish/{id} [post]
func (h *TournamentHandler) FinishTournamentByID(c echo.Context) error {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	tournament, err := h.service.GetTournamentByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if tournament == nil {
		return echo.NewHTTPError(http.StatusNotFound, "tournament not found")
	}
	t, err := h.service.FinishTournamentByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, t)
}
