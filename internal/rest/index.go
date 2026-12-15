package rest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/mapping"
)

func (s *Server) createIndex(c *echo.Context) error {
	if err := c.Request().Context().Err(); err != nil {
		return err
	}
	initial, err := readIndexConfig(c.Request().Body)
	if err != nil {
		return err
	}
	name := c.Param("index")
	if err := s.registry.CreateIndexWithMapping(c.Request().Context(), name, initial); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"acknowledged":        true,
		"shards_acknowledged": true,
		"index":               name,
	})
}

func readIndexConfig(body io.Reader) (*mapping.Mapping, error) {
	dec := json.NewDecoder(body)
	var config map[string]json.RawMessage
	if err := dec.Decode(&config); err == io.EOF {
		return nil, nil
	} else if err != nil || config == nil || dec.Decode(new(json.RawMessage)) != io.EOF {
		return nil, illegalArgument("expected a single JSON object for index configuration")
	}
	for key, value := range config {
		switch key {
		case "mappings":
			continue
		case "settings", "aliases":
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(value, &obj); err != nil || obj == nil || len(obj) != 0 {
				return nil, illegalArgument("only empty settings and aliases are supported")
			}
		default:
			return nil, illegalArgument("unknown index configuration [" + key + "]")
		}
	}
	if raw, ok := config["mappings"]; ok {
		return readMapping(bytes.NewReader(raw))
	}
	return nil, nil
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
