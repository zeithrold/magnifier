package rest

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/engine"
)

type Server struct {
	router *echo.Echo
	engine *engine.Engine
}

func NewServer(eng *engine.Engine) *Server {
	e := echo.New()
	s := &Server{router: e, engine: eng}

	e.HTTPErrorHandler = handleError
	e.Use(productHeaders)
	e.GET("/", s.info)
	e.PUT("/:index", s.createIndex)
	e.GET("/:index", s.getIndex)
	e.HEAD("/:index", s.indexExists)
	e.DELETE("/:index", s.deleteIndex)
	return s
}

func (s *Server) Start(address string) error {
	return s.router.Start(address)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
