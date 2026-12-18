package httpapi

import "net/http"

// apiError is an error response: an HTTP status and a stable code.
//
// Codes are part of the API contract. The app maps them to translated text,
// so responses carry no messages, and internal details such as error strings
// or stack traces never leave the server.
type apiError struct {
	status int
	code   string
}

var (
	errBadRequest        = apiError{http.StatusBadRequest, "bad_request"}
	errAuthRequired      = apiError{http.StatusUnauthorized, "auth_required"}
	errTokenExpired      = apiError{http.StatusUnauthorized, "token_expired"}
	errDeviceRevoked     = apiError{http.StatusUnauthorized, "device_revoked"}
	errActivationFailed  = apiError{http.StatusForbidden, "activation_failed"}
	errForbidden         = apiError{http.StatusForbidden, "forbidden"}
	errFreshAuthRequired = apiError{http.StatusForbidden, "fresh_auth_required"}
	errNotFound          = apiError{http.StatusNotFound, "not_found"}
	errMethodNotAllowed  = apiError{http.StatusMethodNotAllowed, "method_not_allowed"}
	errTooLarge          = apiError{http.StatusRequestEntityTooLarge, "too_large"}
	errRateLimited       = apiError{http.StatusTooManyRequests, "rate_limited"}
	errQuotaExceeded     = apiError{http.StatusTooManyRequests, "quota_exceeded"}
	errInternal          = apiError{http.StatusInternalServerError, "internal"}
	errUnavailable       = apiError{http.StatusServiceUnavailable, "unavailable"}
	errMaintenance       = apiError{http.StatusServiceUnavailable, "maintenance"}
	errAIUnavailable     = apiError{http.StatusServiceUnavailable, "ai_unavailable"}
)

// errorBody is the JSON shape of every error response.
type errorBody struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id"`
}

// writeError sends e, tagged with the ID of the request.
func writeError(w http.ResponseWriter, r *http.Request, e apiError) {
	writeJSON(w, e.status, errorBody{Error: e.code, RequestID: requestID(r.Context())})
}
