package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/engine"
)

const (
	headerElasticProduct   = "X-Elastic-Product"
	elasticProductName     = "Elasticsearch"
	headerMagnifierVersion = "X-Magnifier-Version"
	magnifierVersion       = "0.1.0"

	nodeName             = "magnifier"
	clusterName          = "magnifier"
	compatibilityVersion = "8.0.0"
	tagline              = "You Know, for Search"

	defaultAddress = "127.0.0.1:9200"
)

func main() {
	eng := engine.New()
	if err := newServer(eng).Start(defaultAddress); err != nil {
		log.Fatal(err)
	}
}

type handler struct {
	engine *engine.Engine
}

func newServer(eng *engine.Engine) *echo.Echo {
	h := &handler{engine: eng}
	e := echo.New()
	e.HTTPErrorHandler = handleError
	e.Use(productHeaders)
	e.GET("/", h.info)
	e.PUT("/:index", h.createIndex)
	e.GET("/:index", h.getIndex)
	e.HEAD("/:index", h.indexExists)
	e.DELETE("/:index", h.deleteIndex)
	return e
}

func productHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		headers := c.Response().Header()
		headers.Set(headerElasticProduct, elasticProductName)
		headers.Set(headerMagnifierVersion, magnifierVersion)
		return next(c)
	}
}

func (h *handler) info(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"name":         nodeName,
		"cluster_name": clusterName,
		"version":      map[string]string{"number": compatibilityVersion},
		"tagline":      tagline,
	})
}
