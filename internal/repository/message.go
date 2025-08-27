package repository

import (
	"context"
	"database/sql"
	"lunar_rockets/internal/domain"

	"github.com/google/uuid"
)

type MessageRepository interface {
	Save(m domain.RocketMessage) error

	LoadByRocketID(id uuid.UUID, minSeqNumber int) ([]domain.RocketMessage, error)
}

type DBMessageRepository struct {
	db *sql.DB
}

func NewDBMessageRepository(db *sql.DB) DBMessageRepository {
	return DBMessageRepository{
		db: db,
	}
}

func (r DBMessageRepository) Save(m domain.RocketMessage) error {

	_, err := r.db.ExecContext(context.Background(), `
			INSERT INTO messages (rocket_id, message_number,message_type, payload, message_time)
			VALUES (?, ?, ?, ?, ?)`,
		m.Metadata.Channel,
		m.Metadata.MessageNumber,
		m.Metadata.MessageType,
		m.Payload,
		m.Metadata.MessageTime)

	return err

}

func (r DBMessageRepository) LoadByRocketID(id uuid.UUID, minSeqNumber int) ([]domain.RocketMessage, error) {
	rows, err := r.db.Query(`
		SELECT rocket_id, message_number, message_type, payload, message_time
		FROM messages
		WHERE rocket_id = ? AND message_number > ?
		ORDER BY message_number ASC
	`, id.String(), minSeqNumber)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.RocketMessage

	for rows.Next() {
		var msg domain.RocketMessage
		err := rows.Scan(&msg.Metadata.Channel, &msg.Metadata.MessageNumber, &msg.Metadata.MessageType, &msg.Payload, &msg.Metadata.MessageTime)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil

}
