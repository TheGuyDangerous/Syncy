package api

import (
	"errors"
	"net/http"
	"strconv"
)

const (
	pageSize    = 100
	maxPageSize = 500
)

func page(r *http.Request) (before int64, limit int, err error) {
	q := r.URL.Query()
	limit = pageSize
	if text := q.Get("limit"); text != "" {
		if limit, err = strconv.Atoi(text); err != nil || limit < 1 || limit > maxPageSize {
			return 0, 0, errors.New("limit has to be a number from 1 to 500")
		}
	}
	if text := q.Get("before"); text != "" {
		if before, err = strconv.ParseInt(text, 10, 64); err != nil || before < 1 {
			return 0, 0, errors.New("before has to be the id of an entry")
		}
	}
	return before, limit, nil
}
