package rest

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/exception"
	"github.com/zeithrold/magnifier/internal/index"
	"github.com/zeithrold/magnifier/internal/mapping"
)

func readMapping(body io.Reader) (*mapping.Mapping, error) {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	var m *mapping.Mapping
	if err := dec.Decode(&m); err != nil || m == nil || dec.Decode(new(json.RawMessage)) != io.EOF {
		return nil, &exception.Exception{
			Kind: index.ErrMapping, Status: http.StatusBadRequest,
			Reason: "expected a single mapping object with supported fields", Cause: err,
		}
	}
	return m, nil
}

func (s *Server) getMapping(c *echo.Context) error {
	idx, err := s.registry.GetIndex(c.Request().Context(), c.Param("index"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		idx.Name: map[string]any{"mappings": idx.Mapping()},
	})
}

func (s *Server) putMapping(c *echo.Context) error {
	ctx := c.Request().Context()
	idx, err := s.registry.GetIndex(ctx, c.Param("index"))
	if err != nil {
		return err
	}
	update, err := readMapping(c.Request().Body)
	if err != nil {
		return err
	}
	if err := idx.PutMapping(ctx, update); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]bool{"acknowledged": true})
}
