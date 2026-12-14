package rest

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/engine"
)

const (
	errInvalidConfig     engine.Error = "expected a single JSON object for index configuration"
	errUnsupportedConfig engine.Error = "only empty settings, mappings and aliases are supported"
)

func handleError(c *echo.Context, err error) {
	name := c.Param("index")
	status := http.StatusBadRequest
	var kind, reason string
	switch err {
	case engine.ErrIndexNotFound:
		status = http.StatusNotFound
		kind = "index_not_found_exception"
		reason = fmt.Sprintf("no such index [%s]", name)
	case engine.ErrIndexAlreadyExists:
		kind = "resource_already_exists_exception"
		reason = fmt.Sprintf("index [%s] already exists", name)
	case engine.ErrInvalidIndexName:
		kind = "invalid_index_name_exception"
		reason = fmt.Sprintf("Invalid index name [%s]", name)
	case errInvalidConfig, errUnsupportedConfig:
		kind = "illegal_argument_exception"
		reason = err.Error()
	default:
		echo.DefaultHTTPErrorHandler(false)(c, err)
		return
	}

	if c.Request().Method == http.MethodHead {
		_ = c.NoContent(status)
		return
	}
	cause := map[string]string{"type": kind, "reason": reason, "index": name}
	_ = c.JSON(status, map[string]any{
		"status": status,
		"error": map[string]any{
			"root_cause": []map[string]string{cause},
			"type":       kind,
			"reason":     reason,
			"index":      name,
		},
	})
}
