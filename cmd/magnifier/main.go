package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
)

const (
	headerElasticProduct = "X-Elastic-Product"
	elasticProductName   = "Elasticsearch"

	nodeName             = "magnifier"
	clusterName          = "magnifier"
	compatibilityVersion = "8.0.0"
	tagline              = "You Know, for Search"

	defaultAddress = "127.0.0.1:9200"
)

func main() {
	if err := newServer().Start(defaultAddress); err != nil {
		log.Fatal(err)
	}
}

func newServer() *echo.Echo {
	e := echo.New()
	e.Use(productHeader)
	e.GET("/", info)
	return e
}

func productHeader(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set(headerElasticProduct, elasticProductName)
		return next(c)
	}
}

func info(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"name":         nodeName,
		"cluster_name": clusterName,
		"version":      map[string]string{"number": compatibilityVersion},
		"tagline":      tagline,
	})
}
