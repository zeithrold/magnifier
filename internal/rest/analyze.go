package rest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v5"
	"github.com/zeithrold/magnifier/internal/analysis"
)

const maxAnalyzeTokens = 10_000

type analyzeRequest struct {
	Text      *string  `json:"text"`
	Analyzer  *string  `json:"analyzer"`
	Tokenizer *string  `json:"tokenizer"`
	Filter    []string `json:"filter"`
}

type analyzeToken struct {
	Token       string `json:"token"`
	StartOffset int    `json:"start_offset"`
	EndOffset   int    `json:"end_offset"`
	Type        string `json:"type"`
	Position    int    `json:"position"`
}

func (s *Server) analyze(c *echo.Context) error {
	ctx := c.Request().Context()
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := readJSONBody(c.Request())
	if err != nil {
		return err
	}
	var req analyzeRequest
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if !utf8.Valid(body) || dec.Decode(&req) != nil || dec.Decode(new(json.RawMessage)) != io.EOF {
		return illegalArgument("expected a single analyze request with supported fields")
	}
	if req.Text == nil {
		return illegalArgument("text must be a string")
	}

	var analyzer analysis.Analyzer
	switch {
	case req.Analyzer != nil:
		if req.Tokenizer != nil || req.Filter != nil {
			return illegalArgument("analyzer cannot be combined with tokenizer or filter")
		}
		analyzer, err = s.analysis.Analyzer(*req.Analyzer)
	case req.Tokenizer != nil:
		analyzer, err = s.analysis.Build(*req.Tokenizer, req.Filter)
	case req.Filter != nil:
		return illegalArgument("filter requires a tokenizer")
	default:
		analyzer, err = s.analysis.Analyzer("standard")
	}
	if err != nil {
		return illegalArgument(err.Error())
	}

	stream := analyzer.Analyze(strings.NewReader(*req.Text))
	tokens := make([]analyzeToken, 0)
	for stream.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(tokens) == maxAnalyzeTokens {
			return illegalArgument("analysis exceeded the limit of 10000 tokens")
		}
		t := stream.Token()
		tokens = append(tokens, analyzeToken{
			Token: t.Term, StartOffset: t.StartOffset, EndOffset: t.EndOffset,
			Type: t.Type.String(), Position: t.Position,
		})
	}
	if err := stream.Err(); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"tokens": tokens})
}
