package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

const (
	nodeName             = "magnifier"
	clusterName          = "magnifier"
	compatibilityVersion = "8.0.0"
	tagline              = "You Know, for Search"
)

func (s *Server) info(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"name":         nodeName,
		"cluster_name": clusterName,
		"version":      map[string]string{"number": compatibilityVersion},
		"tagline":      tagline,
	})
}
