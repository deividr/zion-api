package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/deividr/zion-api/internal/domain"
)

func errorStatus(err error) int {
	if errors.Is(err, domain.ErrNotFound) {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

func parsePagination(limitParam, pageParam string) (domain.Pagination, error) {
	limit, err := strconv.Atoi(limitParam)
	if err != nil || limit < 1 {
		return domain.Pagination{}, fmt.Errorf("limit must be a positive integer")
	}

	page, err := strconv.Atoi(pageParam)
	if err != nil || page < 1 {
		return domain.Pagination{}, fmt.Errorf("page must be a positive integer")
	}

	return domain.Pagination{Limit: limit, Page: page}, nil
}
