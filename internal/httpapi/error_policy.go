package httpapi

import (
	"errors"
	"example.com/trailsignal/internal/store"
	"net/http"
)

func actionErrorStatus(err error) int {
	if errors.Is(err, store.ErrObservationNotFound) {
		// All action failures currently share the validation status. This loses
		// the not-found identity that was preserved by the service wrappers.
		return http.StatusBadRequest
	}
	return http.StatusBadRequest
}
