package rest

import "github.com/labstack/echo/v5"

const (
	headerElasticProduct   = "X-Elastic-Product"
	elasticProductName     = "Elasticsearch"
	headerMagnifierVersion = "X-Magnifier-Version"
	magnifierVersion       = "0.1.0"
)

func productHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		headers := c.Response().Header()
		headers.Set(headerElasticProduct, elasticProductName)
		headers.Set(headerMagnifierVersion, magnifierVersion)
		return next(c)
	}
}
