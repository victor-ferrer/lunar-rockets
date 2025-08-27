package repository

import (
	"database/sql"
	"lunar_rockets/internal/domain"

	"github.com/google/uuid"
)

type SnapshotRepository struct {
	db *sql.DB
}

func NewSnapshotRepository(db *sql.DB) *SnapshotRepository {
	return &SnapshotRepository{
		db: db,
	}
}

func (r *SnapshotRepository) LoadByID(id uuid.UUID) (*domain.RocketAggregate, error) {

	row := r.db.QueryRow(`
		SELECT rocket_id, seq_number, type, speed, mission, exploded_reason
		FROM snapshots
		WHERE rocket_id = ?
	`, id.String())

	result := domain.NewRocketAggregate()

	err := row.Scan(&result.Id, &result.SeqNumber, &result.RocketType, &result.Speed, &result.Mission, &result.ExplodedReason)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *SnapshotRepository) Save(snp domain.RocketAggregate) error {
	_, err := r.db.Exec(`
		INSERT INTO snapshots (rocket_id, seq_number, type, speed, mission, exploded_reason)
		VALUES (?, ?, ?, ?, ?, ?)
	`, snp.Id.String(), snp.SeqNumber, snp.RocketType, snp.Speed, snp.Mission, snp.ExplodedReason)

	return err
}

func (r *SnapshotRepository) Update(snp domain.RocketAggregate) error {
	_, err := r.db.Exec(`
		UPDATE snapshots
		SET seq_number = ?, type = ?, speed = ?, mission = ?, exploded_reason = ?
		WHERE rocket_id = ?
	`, snp.SeqNumber, snp.RocketType, snp.Speed, snp.Mission, snp.ExplodedReason, snp.Id.String())

	return err
}

func (r *SnapshotRepository) LoadAll() []domain.RocketAggregate {
	rows, err := r.db.Query(`
		SELECT rocket_id, seq_number, type, speed, mission, exploded_reason
		FROM snapshots
		order by rocket_id asc
	`)

	if err != nil {
		return nil
	}

	var results []domain.RocketAggregate

	for rows.Next() {
		result := domain.NewRocketAggregate()
		err := rows.Scan(&result.Id, &result.SeqNumber, &result.RocketType, &result.Speed, &result.Mission, &result.ExplodedReason)
		if err != nil {
			return nil
		}
		results = append(results, *result)
	}

	return results
}
