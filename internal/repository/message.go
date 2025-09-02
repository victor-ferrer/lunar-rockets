package repository

import (
	database "lunar_rockets/infrastructure/database"
	"lunar_rockets/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type MessageRepository interface {
	Save(m domain.RocketMessage) error

	LoadByRocketID(id uuid.UUID, minSeqNumber int) ([]domain.RocketMessage, error)
}

type DBMessageRepository struct {
	db *sqlx.DB
}

func NewDBMessageRepository(db *sqlx.DB) DBMessageRepository {
	return DBMessageRepository{
		db: db,
	}
}

func (r DBMessageRepository) Save(m domain.RocketMessage) error {

	query := `INSERT INTO messages (rocket_id, message_number,message_type, payload, message_time)
			VALUES (?, ?, ?, ?, ?)`

	_, err := database.ExecRebound(r.db, query,
		m.Metadata.Channel,
		m.Metadata.MessageNumber,
		m.Metadata.MessageType,
		m.Payload,
		m.Metadata.MessageTime)

	return err

}

func (r DBMessageRepository) LoadByRocketID(id uuid.UUID, minSeqNumber int) ([]domain.RocketMessage, error) {
	query := `SELECT rocket_id, message_number, message_type, payload, message_time
		FROM messages
		WHERE rocket_id = ? AND message_number > ?
		ORDER BY message_number ASC`

	rows, err := database.QueryRebound(r.db, query, id.String(), minSeqNumber)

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
