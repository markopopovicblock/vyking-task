package middleware

import (
	"errors"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"github.com/labstack/echo/v4"
	"net/http"
)

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func HttpErrorHandler(err error, ctx echo.Context) {
	var code = http.StatusInternalServerError
	var message interface{}

	switch e := err.(type) {

	case *echo.HTTPError:
		code = e.Code

		if errStruct, ok := e.Message.(Error); ok {
			message = errStruct
		} else {
			message = Error{
				Code:    e.Code,
				Message: fmt.Sprintf("%v", e.Message),
			}
		}

	case *mysql.MySQLError:
		switch e.Number {
		case 1062:
			code = http.StatusConflict
			message = Error{
				Code:    int(e.Number),
				Message: "duplicate entry",
			}
		case 1452:
			code = http.StatusBadRequest
			message = Error{
				Code:    int(e.Number),
				Message: "foreign key constraint failed",
			}
		default:
			code = http.StatusInternalServerError
			message = Error{
				Code:    int(e.Number),
				Message: fmt.Sprintf("database error - %s", e.Message),
			}
		}

	default:
		if errors.Is(err, echo.ErrNotFound) {
			code = http.StatusNotFound
			message = Error{
				Code:    http.StatusNotFound,
				Message: "resource not found",
			}
		} else {
			message = Error{
				Code:    http.StatusInternalServerError,
				Message: err.Error(),
			}
		}
	}

	if !ctx.Response().Committed {
		ctx.JSON(code, message)
	}
}
