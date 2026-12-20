package server

import (
	"context"
	"errors"
	"net/http"
)

func findByPathID[T any](
	w http.ResponseWriter,
	r *http.Request,
	get func(ctx context.Context, id string) (T, error),
	errNotFound error,
	onError func(err error),
) (T, bool) {
	v, err := get(r.Context(), r.PathValue("id"))
	if err == nil {
		return v, true
	}
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
	} else {
		onError(err)
	}
	var zero T
	return zero, false
}
