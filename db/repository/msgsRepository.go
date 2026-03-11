package db

// package repository (or db)

import (
	"context"
	"database/sql" // Needed for sql.DB
	"time"

	sqlc "echo/db/sqlc_generated" // Your sqlc generated package
)

// MessageRepository defines the interface for message data operations.
type MessageRepository interface {
	CreateMessage(ctx context.Context, params sqlc.CreateMessageParams) (sqlc.Message, error)
	GetLobbyMessages(ctx context.Context, params sqlc.GetLobbyMessagesWithSenderParams) ([]sqlc.GetLobbyMessagesWithSenderRow, error)
	DeleteOldMessages(ctx context.Context, olderThan time.Time) (int64, error)
}

// PostgresMessageRepository implements MessageRepository for PostgreSQL.
type PostgresMessageRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

// NewPostgresMessageRepository creates a new PostgresMessageRepository.
func NewPostgresMessageRepository(db *sql.DB) *PostgresMessageRepository {
	return &PostgresMessageRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

// Ensure implementation satisfies the interface.
var _ MessageRepository = (*PostgresMessageRepository)(nil)

func (r *PostgresMessageRepository) CreateMessage(ctx context.Context, params sqlc.CreateMessageParams) (sqlc.Message, error) {
	return r.queries.CreateMessage(ctx, params)
}

func (r *PostgresMessageRepository) GetLobbyMessages(ctx context.Context, params sqlc.GetLobbyMessagesWithSenderParams) ([]sqlc.GetLobbyMessagesWithSenderRow, error) {
	messages, err := r.queries.GetLobbyMessagesWithSender(ctx, params)
	if err != nil {
		if err == sql.ErrNoRows {
			return []sqlc.GetLobbyMessagesWithSenderRow{}, nil
		}
		return nil, err
	}
	return messages, nil
}

func (r *PostgresMessageRepository) DeleteOldMessages(ctx context.Context, olderThan time.Time) (int64, error) {
	result, err := r.queries.DeleteOldMessages(ctx, olderThan)
	if err != nil {
		return 0, err
	}
	return result, nil
}
