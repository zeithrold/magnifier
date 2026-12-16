package rest

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/zeithrold/magnifier/internal/indices"
)

func TestAnalyzeIntegration(t *testing.T) {
	es := newTestClient(t)
	const standard = `{"tokens":[
		{"token":"hello","start_offset":0,"end_offset":5,"type":"<ALPHANUM>","position":0},
		{"token":"world","start_offset":6,"end_offset":11,"type":"<ALPHANUM>","position":1},
		{"token":"中","start_offset":12,"end_offset":13,"type":"<IDEOGRAPHIC>","position":2},
		{"token":"国","start_offset":13,"end_offset":14,"type":"<IDEOGRAPHIC>","position":3},
		{"token":"👋","start_offset":15,"end_offset":17,"type":"<EMOJI>","position":4}
	]}`
	for _, tc := range []struct {
		body string
		want string
	}{
		{`{"text":"Hello WORLD 中国 👋"}`, standard},
		{`{"analyzer":"standard","text":"Hello WORLD 中国 👋"}`, standard},
		{`{"tokenizer":"standard","text":"Hello!"}`,
			`{"tokens":[{"token":"Hello","start_offset":0,"end_offset":5,"type":"<ALPHANUM>","position":0}]}`},
		{`{"tokenizer":"standard","filter":["lowercase"],"text":"Go 👩🏽‍💻 1️⃣!"}`,
			`{"tokens":[
				{"token":"go","start_offset":0,"end_offset":2,"type":"<ALPHANUM>","position":0},
				{"token":"👩🏽‍💻","start_offset":3,"end_offset":10,"type":"<EMOJI>","position":1},
				{"token":"1️⃣","start_offset":11,"end_offset":14,"type":"<EMOJI>","position":2}
			]}`},
		{`{"tokenizer":"standard","text":"ภาษาไทย"}`,
			`{"tokens":[{"token":"ภาษาไทย","start_offset":0,"end_offset":7,"type":"<SOUTHEAST_ASIAN>","position":0}]}`},
		{`{"tokenizer":"standard","text":"中あカナ한글"}`,
			`{"tokens":[
				{"token":"中","start_offset":0,"end_offset":1,"type":"<IDEOGRAPHIC>","position":0},
				{"token":"あ","start_offset":1,"end_offset":2,"type":"<HIRAGANA>","position":1},
				{"token":"カナ","start_offset":2,"end_offset":4,"type":"<KATAKANA>","position":2},
				{"token":"한글","start_offset":4,"end_offset":6,"type":"<HANGUL>","position":3}
			]}`},
		{`{"tokenizer":"standard","filter":["lowercase"],"text":"Main.GO 3.14"}`,
			`{"tokens":[{"token":"main.go","start_offset":0,"end_offset":7,"type":"<ALPHANUM>","position":0},{"token":"3.14","start_offset":8,"end_offset":12,"type":"<NUM>","position":1}]}`},
		{`{"analyzer":"whitespace","text":"Go, Go!"}`,
			`{"tokens":[{"token":"Go,","start_offset":0,"end_offset":3,"type":"word","position":0},{"token":"Go!","start_offset":4,"end_offset":7,"type":"word","position":1}]}`},
		{`{"tokenizer":"whitespace","filter":["lowercase"],"text":"猫😀 Go"}`,
			`{"tokens":[{"token":"猫😀","start_offset":0,"end_offset":3,"type":"word","position":0},{"token":"go","start_offset":4,"end_offset":6,"type":"word","position":1}]}`},
		{`{"tokenizer":"whitespace","text":""}`, `{"tokens":[]}`},
	} {
		res, err := es.Indices.Analyze(es.Indices.Analyze.WithBody(strings.NewReader(tc.body)))
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("analyze returned %d: %s (%v)", res.StatusCode, data, err)
		}
		var got, want any
		if json.Unmarshal(data, &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %s, want %s", data, tc.want)
		}
	}
}

func TestAnalyzeValidation(t *testing.T) {
	server := NewServer(indices.New())
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/_analyze", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		return rec
	}
	for _, body := range []string{
		"", `{}`, `{}{}`, `{"analyzer":"whitespace"}`, `{"text":"Go","filter":["lowercase"]}`,
		`{"text":42,"analyzer":"whitespace"}`,
		`{"text":"Go","analyzer":"unknown"}`,
		`{"text":"Go","tokenizer":"unknown"}`,
		`{"text":"Go","tokenizer":"whitespace","filter":["missing"]}`,
		`{"text":"Go","analyzer":"whitespace","filter":["lowercase"]}`,
		`{"text":"Go","analyzer":"whitespace","tokenizer":"whitespace"}`,
		`{"text":"Go","analyzer":"whitespace","explain":true}`,
	} {
		rec := post(body)
		var result struct {
			Status int
			Error  struct{ Type, Reason string }
		}
		if rec.Code != 400 || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.Status != 400 ||
			result.Error.Type != "illegal_argument_exception" || result.Error.Reason == "" {
			t.Fatalf("unexpected response for %q: %d %s", body, rec.Code, rec.Body)
		}
	}
	for _, tc := range []struct{ count, status int }{{10000, 200}, {10001, 400}} {
		rec := post(`{"analyzer":"whitespace","text":"` + strings.Repeat("a ", tc.count) + `"}`)
		if rec.Code != tc.status {
			t.Fatalf("%d tokens: status %d", tc.count, rec.Code)
		}
	}
}
