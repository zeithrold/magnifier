package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

func (h *handler) createIndex(c *echo.Context) error {
	if err := checkIndexConfig(c.Request().Body); err != nil {
		return err
	}
	name := c.Param("index")
	if err := h.engine.CreateIndex(name); err != nil {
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
		return errInvalidConfig
	}
	for key, value := range config {
		if (key != "settings" && key != "mappings" && key != "aliases") || value == nil || len(value) != 0 {
			return errUnsupportedConfig
		}
	}
	return nil
}

func (h *handler) getIndex(c *echo.Context) error {
	idx, err := h.engine.GetIndex(c.Param("index"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		idx.Name: map[string]any{
			"aliases":  map[string]any{},
			"mappings": map[string]any{},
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

func (h *handler) indexExists(c *echo.Context) error {
	if _, err := h.engine.GetIndex(c.Param("index")); err != nil {
		return err
	}
	return c.NoContent(http.StatusOK)
}

func (h *handler) deleteIndex(c *echo.Context) error {
	if err := h.engine.DeleteIndex(c.Param("index")); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]bool{"acknowledged": true})
}
