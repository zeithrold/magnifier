package engine

import "testing"

func TestIndexLifecycle(t *testing.T) {
	e := New()
	if err := e.CreateIndex("articles"); err != nil {
		t.Fatal(err)
	}
	idx, err := e.GetIndex("articles")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Name != "articles" || idx.Documents == nil {
		t.Fatalf("unexpected index: %+v", idx)
	}
	if _, err := New().GetIndex("articles"); err != ErrIndexNotFound {
		t.Fatalf("lookup in separate engine: %v", err)
	}
	if err := e.DeleteIndex("articles"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.GetIndex("articles"); err != ErrIndexNotFound {
		t.Fatalf("lookup after deletion: %v", err)
	}
	if err := e.DeleteIndex("articles"); err != ErrIndexNotFound {
		t.Fatalf("repeat deletion: %v", err)
	}
}

func TestConcurrentCreateIndex(t *testing.T) {
	e := New()
	const workers = 16
	results := make(chan error, workers)
	for range workers {
		go func() { results <- e.CreateIndex("articles") }()
	}
	created := 0
	for range workers {
		switch err := <-results; err {
		case nil:
			created++
		case ErrIndexAlreadyExists:
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if created != 1 {
		t.Fatalf("got %d successful creates, want 1", created)
	}
}
