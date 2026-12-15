package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/analysis"
	"github.com/zeithrold/magnifier/internal/indices"
	"github.com/zeithrold/magnifier/internal/logging"
)

type Server struct {
	router   *echo.Echo
	registry *indices.Registry
	analysis *analysis.Registry
}

func NewServer(registry *indices.Registry) *Server {
	e := echo.New()
	e.Logger = logging.Module("rest")
	s := &Server{router: e, registry: registry, analysis: analysis.NewRegistry()}

	e.HTTPErrorHandler = handleError
	e.Use(requestLogger, productHeaders)
	e.GET("/", s.info)
	e.POST("/_analyze", s.analyze)
	e.PUT("/:index", s.createIndex)
	e.GET("/:index", s.getIndex)
	e.HEAD("/:index", s.indexExists)
	e.DELETE("/:index", s.deleteIndex)

	e.GET("/:index/_mapping", s.getMapping)
	e.PUT("/:index/_mapping", s.putMapping)

	e.PUT("/:index/_doc/:id", s.indexDocument)
	e.POST("/:index/_doc", s.indexDocument)
	e.GET("/:index/_doc/:id", s.getDocument)
	e.HEAD("/:index/_doc/:id", s.getDocument)
	e.DELETE("/:index/_doc/:id", s.deleteDocument)
	return s
}

func (s *Server) Start(address string) error {
	return s.router.Start(address)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
