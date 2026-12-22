package postgres

import (
	"errors"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const invalidTextRepresentation = "22P02"

func notFoundOr(err error, message string) error {
	var pgErr *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == invalidTextRepresentation) {
		return fmt.Errorf("%s: %w", message, domain.ErrNotFound)
	}
	return fmt.Errorf("%s: %w", message, err)
}

func requireAffected(tag pgconn.CommandTag, message string) error {
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", message, domain.ErrNotFound)
	}
	return nil
}
