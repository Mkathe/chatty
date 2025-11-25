package store

import (
	"chatty/internal/model"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/go-hclog"
)

type StoreMessage struct {
	db     *sql.DB
	logger hclog.Logger
}

func NewStoreMessage(db *sql.DB, logger hclog.Logger) *StoreMessage {
	return &StoreMessage{
		db:     db,
		logger: logger,
	}
}

func (s *StoreMessage) SaveMessage(ctx context.Context, msg *model.Message) error {
	if msg.Id == uuid.Nil {
		msg.Id = uuid.New()
	}

	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}

	_, err := s.db.ExecContext(ctx, `
        INSERT INTO chat_messages (id, hub_id, user_id, username, content, created_at)
        VALUES ($1, $2, $3, $4, $5, $6)
    `, msg.Id, msg.HubId, msg.UserId, msg.Username, msg.Content, msg.CreatedAt)

	return err
}

func (s *StoreMessage) GetLastMessage(ctx context.Context, hubId uuid.UUID, limit int) ([]*model.Message, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, hub_id, user_id, username, content, created_at
		FROM chat_messages
		WHERE hub_id = $1
		ORDER BY created_at DESC
		LIMIT $2`, hubId, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := []*model.Message{}
	for rows.Next() {
		msg := &model.Message{}
		err = rows.Scan(&msg.Id, &msg.HubId, &msg.UserId, &msg.Username, &msg.Content, &msg.CreatedAt)
		if err != nil {
			s.logger.Error("failed rows.Scan", "error", err)
			return nil, err
		}
		messages = append(messages, msg)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}
