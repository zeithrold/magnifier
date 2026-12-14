package rest

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/engine"
)

const (
	errInvalidDocument  engine.Error = "expected a single JSON object as document source"
	errUnsupportedMedia engine.Error = "expected a JSON content type"
	errDocumentTooLarge engine.Error = "document exceeds 100 MiB"
	errUnsupportedWrite engine.Error = "conditional writes and custom operation types are not supported"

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
	case errInvalidDocument:
		kind, reason = "mapper_parsing_exception", err.Error()
	case errUnsupportedMedia:
		status = http.StatusUnsupportedMediaType
		kind, reason = "content_type_exception", err.Error()
	case errDocumentTooLarge:
		status = http.StatusRequestEntityTooLarge
		kind, reason = "content_too_long_exception", err.Error()
	case errInvalidConfig, errUnsupportedConfig, errUnsupportedWrite:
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
