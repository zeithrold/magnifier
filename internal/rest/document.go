package rest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"unicode/utf8"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/engine"
	"github.com/zeithrold/magnifier/internal/exception"
)

const (
	primaryTerm      = 1
	maxDocumentBytes = 100 << 20
)

func readDocument(r *http.Request) (json.RawMessage, error) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (media != "application/json" && media != "application/vnd.elasticsearch+json") {
		return nil, &exception.Exception{
			Kind: errUnsupportedMedia, Status: http.StatusUnsupportedMediaType,
			Reason: "expected a JSON content type", Cause: err,
		}
	}
	source, err := io.ReadAll(io.LimitReader(r.Body, maxDocumentBytes+1))
	if err != nil {
		return nil, invalidDocument(err)
	}
	if len(source) > maxDocumentBytes {
		return nil, &exception.Exception{
			Kind: errDocumentTooLarge, Status: http.StatusRequestEntityTooLarge,
			Reason: "document exceeds 100 MiB",
		}
	}
	data := bytes.TrimSpace(source)
	if len(data) == 0 || data[0] != '{' || !utf8.Valid(source) || !json.Valid(source) {
		return nil, invalidDocument(nil)
	}
	return source, nil
}

// Never silently turn a conditional write into an unconditional one.
func unsupportedWrite(r *http.Request) bool {
	q := r.URL.Query()
	return q.Has("if_seq_no") || q.Has("if_primary_term") || q.Has("version") ||
		q.Has("version_type") || q.Has("op_type")
}

func (s *Server) indexDocument(c *echo.Context) error {
	if unsupportedWrite(c.Request()) {
		return unsupportedWriteError()
	}
	source, err := readDocument(c.Request())
	if err != nil {
		return err
	}
	idx, err := s.engine.GetOrCreateIndex(c.Param("index"))
	if err != nil {
		return err
	}

	var result engine.WriteResult
	if c.Request().Method == http.MethodPost {
		result, err = idx.CreateDocument(source)
	} else {
		result, err = idx.PutDocument(c.Param("id"), source)
	}
	if err != nil {
		return err
	}
	return writeDocumentResult(c, idx.Name, result)
}

func (s *Server) deleteDocument(c *echo.Context) error {
	if unsupportedWrite(c.Request()) {
		return unsupportedWriteError()
	}
	idx, err := s.engine.GetIndex(c.Param("index"))
	if err != nil {
		return err
	}
	return writeDocumentResult(c, idx.Name, idx.DeleteDocument(c.Param("id")))
}

func writeDocumentResult(c *echo.Context, index string, result engine.WriteResult) error {
	status := http.StatusOK
	switch result.Result {
	case engine.ResultCreated:
		status = http.StatusCreated
		c.Response().Header().Set("Location", "/"+url.PathEscape(index)+"/_doc/"+url.PathEscape(result.ID))
	case engine.ResultNotFound:
		status = http.StatusNotFound
	}
	return c.JSON(status, map[string]any{
		"_index":        index,
		"_id":           result.ID,
		"_version":      result.Version,
		"_seq_no":       result.SeqNo,
		"_primary_term": primaryTerm,
		"result":        result.Result,
		"_shards":       map[string]int{"total": 1, "successful": 1, "failed": 0},
	})
}

func (s *Server) getDocument(c *echo.Context) error {
	idx, err := s.engine.GetIndex(c.Param("index"))
	if err != nil {
		return err
	}
	id := c.Param("id")
	if c.Request().Method == http.MethodHead {
		if !idx.HasDocument(id) {
			return c.NoContent(http.StatusNotFound)
		}
		return c.NoContent(http.StatusOK)
	}
	doc, err := idx.GetDocument(id)
	if errors.Is(err, engine.ErrDocumentNotFound) {
		return c.JSON(http.StatusNotFound, map[string]any{"_index": idx.Name, "_id": id, "found": false})
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"_index":        idx.Name,
		"_id":           id,
		"found":         true,
		"_version":      doc.Version,
		"_seq_no":       doc.SeqNo,
		"_primary_term": primaryTerm,
		"_source":       doc.Source,
	})
}
