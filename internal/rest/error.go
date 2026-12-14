package rest

import (
	"context"
	"errors"
	"maps"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/exception"
)

const (
	errTaskCancelled    exception.Kind = "task_cancelled_exception"
	errTimeout          exception.Kind = "timeout_exception"
	errIllegalArgument  exception.Kind = "illegal_argument_exception"
	errInvalidDocument  exception.Kind = "mapper_parsing_exception"
	errUnsupportedMedia exception.Kind = "content_type_exception"
	errDocumentTooLarge exception.Kind = "content_too_long_exception"
)

func illegalArgument(reason string) *exception.Exception {
	return &exception.Exception{Kind: errIllegalArgument, Status: http.StatusBadRequest, Reason: reason}
}

func unsupportedWriteError() *exception.Exception {
	return illegalArgument("conditional writes and custom operation types are not supported")
}

func invalidDocument(cause error) *exception.Exception {
	return &exception.Exception{
		Kind: errInvalidDocument, Status: http.StatusBadRequest,
		Reason: "expected a single JSON object as document source",
		Cause:  cause,
	}
}

func handleError(c *echo.Context, err error) {
	var ex *exception.Exception
	switch {
	case errors.Is(err, context.Canceled):
		// 499 denotes a client closing a request before the response is ready.
		ex = &exception.Exception{Kind: errTaskCancelled, Status: 499, Reason: "request canceled"}
	case errors.Is(err, context.DeadlineExceeded):
		ex = &exception.Exception{Kind: errTimeout, Status: http.StatusRequestTimeout, Reason: "request deadline exceeded"}
	case !errors.As(err, &ex):
		echo.DefaultHTTPErrorHandler(false)(c, err)
		return
	}
	if c.Request().Method == http.MethodHead {
		_ = c.NoContent(ex.Status)
		return
	}
	_ = c.JSON(ex.Status, map[string]any{
		"status": ex.Status,
		"error":  errorBody(ex, c.Param("index")),
	})
}

func errorBody(ex *exception.Exception, index string) map[string]any {
	body := exceptionFields(ex)
	if _, ok := body["index"]; !ok && index != "" {
		body["index"] = index
	}

	// Only structured causes are safe to expose. Keep raw Go errors for Unwrap.
	root := body
	for errors.As(ex.Cause, &ex) {
		cause := exceptionFields(ex)
		root["caused_by"] = cause
		root = cause
	}
	body["root_cause"] = []map[string]any{maps.Clone(root)}
	return body
}

func exceptionFields(ex *exception.Exception) map[string]any {
	fields := make(map[string]any, len(ex.Metadata)+2)
	maps.Copy(fields, ex.Metadata)
	fields["type"] = ex.Kind
	fields["reason"] = ex.Reason
	return fields
}
