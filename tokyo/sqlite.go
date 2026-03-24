package tokyo

import (
	"database/sql"
	"errors"
	"log/slog"

	_ "modernc.org/sqlite"
)

func New() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "./sqlite.db")

	if err != nil {
		return nil, errors.New("failed to open db")
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return nil, err
	}

	slog.Info("Successfully opened db")

	return db, nil
}
