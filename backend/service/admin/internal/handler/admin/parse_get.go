package admin

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// ParseGetRequest parses query parameters from a GET request.
// Uses ParsePath + ParseForm + ParseHeaders only (no ParseJsonBody).
// httpx.Parse includes ParseJsonBody which for GET requests processes
// a nil map and overwrites form-parsed values with tag defaults.
func ParseGetRequest(r *http.Request, v any) error {
	if err := httpx.ParsePath(r, v); err != nil {
		return err
	}
	if err := httpx.ParseForm(r, v); err != nil {
		return err
	}
	return httpx.ParseHeaders(r, v)
}
