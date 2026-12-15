package rest

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

func (s *Server) createIndex(c *echo.Context) error {
	if err := c.Request().Context().Err(); err != nil {
		return err
	}
	if err := checkIndexConfig(c.Request().Body); err != nil {
		return err
	}
	name := c.Param("index")
	if err := s.registry.CreateIndex(c.Request().Context(), name); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"acknowledged":        true,
		"shards_acknowledged": true,
		"index":               name,
	})
}

// Until index configuration is supported, accept only empty objects.
func checkIndexConfig(body io.Reader) error {
	dec := json.NewDecoder(body)
	var config map[string]map[string]json.RawMessage
	if err := dec.Decode(&config); err == io.EOF {
		return nil
	} else if err != nil || config == nil || dec.Decode(new(json.RawMessage)) != io.EOF {
		return illegalArgument("expected a single JSON object for index configuration")
	}
	for key, value := range config {
		if (key != "settings" && key != "mappings" && key != "aliases") || value == nil || len(value) != 0 {
			return illegalArgument("only empty settings, mappings and aliases are supported")
		}
	}
	return nil
}

func (s *Server) getIndex(c *echo.Context) error {
	idx, err := s.registry.GetIndex(c.Request().Context(), c.Param("index"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		idx.Name: map[string]any{
			"aliases":  map[string]any{},
			"mappings": idx.Mapping(),
			"settings": map[string]any{
				"index": map[string]string{
					"provided_name":      idx.Name,
					"uuid":               idx.UUID,
					"creation_date":      strconv.FormatInt(idx.CreatedAt.UnixMilli(), 10),
					"number_of_shards":   "1",
					"number_of_replicas": "0",
				},
			},
		},
	})
}

func (s *Server) indexExists(c *echo.Context) error {
	if _, err := s.registry.GetIndex(c.Request().Context(), c.Param("index")); err != nil {
		return err
	}
	return c.NoContent(http.StatusOK)
}

func (s *Server) deleteIndex(c *echo.Context) error {
	if err := s.registry.DeleteIndex(c.Request().Context(), c.Param("index")); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]bool{"acknowledged": true})
}
