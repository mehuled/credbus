package handlers

import (
	"database/sql"

	"redbus/database"
)

type Handler struct {
	db *database.DB
}

func New(db *database.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) getDB() *sql.DB {
	return h.db.DB
}

