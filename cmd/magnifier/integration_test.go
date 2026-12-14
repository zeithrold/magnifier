package main

import (
	"net/http/httptest"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/zeithrold/magnifier/internal/engine"
)

func TestInfoIntegration(t *testing.T) {
	server := httptest.NewServer(newServer(engine.New()))
	defer server.Close()

	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{server.URL},
	})
	if err != nil {
		t.Fatal(err)
	}

	res, err := es.Info(es.Info.WithContext(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	checkInfoResponse(t, res.StatusCode, res.Header, res.Body)
}
