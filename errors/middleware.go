package errors

import (
	"errors"
	"github.com/labstack/echo/v4"
)

func CustomHTTPErrorHandler(err error, c echo.Context) {
	e := HttpError{}
	if errors.As(err, &e) {
		if bodyAllowedForStatus(e.Code) {
			c.Echo().DefaultHTTPErrorHandler(echo.NewHTTPError(e.Code, err.Error()), c)
		} else {
			c.NoContent(e.Code)
		}
		return
	}
	c.Echo().DefaultHTTPErrorHandler(err, c)
}

// bodyAllowedForStatus reports whether a given response status code permits a body. See RFC 7230, section 3.3.
// Copied from Golang standard library src/net/http/transfer.go.
func bodyAllowedForStatus(status int) bool {
	switch {
	case status >= 100 && status <= 199:
		return false
	case status == 204:
		return false
	case status == 304:
		return false
	}
	return true
}
