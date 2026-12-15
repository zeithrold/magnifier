package rest

import (
	"io"
	"mime"
	"net/http"

	"github.com/zeithrold/magnifier/internal/exception"
)

const maxJSONBytes = 100 << 20

func readJSONBody(r *http.Request) ([]byte, error) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (media != "application/json" && media != "application/vnd.elasticsearch+json") {
		return nil, &exception.Exception{
			Kind: errUnsupportedMedia, Status: http.StatusUnsupportedMediaType,
			Reason: "expected a JSON content type", Cause: err,
		}
	}
	source, err := io.ReadAll(io.LimitReader(r.Body, maxJSONBytes+1))
	if err != nil {
		return nil, illegalArgument("failed to read JSON request body")
	}
	if len(source) > maxJSONBytes {
		return nil, &exception.Exception{
			Kind: errDocumentTooLarge, Status: http.StatusRequestEntityTooLarge,
			Reason: "request exceeds 100 MiB",
		}
	}
	return source, nil
}
