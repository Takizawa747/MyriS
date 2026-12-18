package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

const contentTypeJSON = "application/json; charset=utf-8"

// writeJSON sends v as the response body with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		// Only unsupported types fail to encode, which is a programming error.
		// The recovery middleware turns the panic into a logged 500.
		panic(fmt.Errorf("httpapi: encode response: %w", err))
	}
	body = append(body, '\n')
	h := w.Header()
	h.Set("Content-Type", contentTypeJSON)
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body) // the client may be gone; nothing left to do then
}

// decodeJSON decodes the request body into dst, strictly: the body must hold
// exactly one JSON value, unknown object fields are rejected, and it must
// fit the route's body limit. On failure decodeJSON sends 400 bad_request or
// 413 too_large and returns false; the handler must then return.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	// Routes already limit the body (see router.handle). This cap is a
	// backstop for a handler that ends up mounted some other way.
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, largeBodyLimit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeDecodeError(w, r, err)
		return false
	}
	// Anything after the value other than white space is an error, including
	// a second value.
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		writeDecodeError(w, r, err)
		return false
	}
	return true
}

func writeDecodeError(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, r, errTooLarge)
		return
	}
	writeError(w, r, errBadRequest)
}
