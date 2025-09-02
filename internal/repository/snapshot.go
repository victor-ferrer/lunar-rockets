package repository

import (
	"fmt"
	database "lunar_rockets/infrastructure/database"
	"lunar_rockets/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type DBSnapshotRepository struct {
	db *sqlx.DB
}

func NewDBSnapshotRepository(db *sqlx.DB) *DBSnapshotRepository {
	return &DBSnapshotRepository{
		db: db,
	}
}

func (r *DBSnapshotRepository) LoadByID(id uuid.UUID) (*domain.RocketAggregate, error) {

	query := `SELECT rocket_id, seq_number, type, speed, mission, exploded_reason
		FROM snapshots
		WHERE rocket_id = ?`

	row, err := database.QueryRebound(r.db, query, id.String())

	if err != nil {
		return nil, err
	}
	defer row.Close()

	if !row.Next() {
		return nil, fmt.Errorf("snapshot not found for rocket %s", id.String())
	}

	result := domain.NewRocketAggregate()

	err = row.Scan(&result.Id, &result.SeqNumber, &result.RocketType, &result.Speed, &result.Mission, &result.ExplodedReason)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *DBSnapshotRepository) Save(snp domain.RocketAggregate) error {

	query := `INSERT INTO snapshots (rocket_id, seq_number, type, speed, mission, exploded_reason)
			VALUES (?, ?, ?, ?, ?, ?)`

	_, err := database.ExecRebound(r.db, query, snp.Id.String(), snp.SeqNumber, snp.RocketType, snp.Speed, snp.Mission, snp.ExplodedReason)

	return err
}

func (r *DBSnapshotRepository) Update(snp domain.RocketAggregate) error {

	query := `UPDATE snapshots
			SET seq_number = ?, type = ?, speed = ?, mission = ?, exploded_reason = ?
			WHERE rocket_id = ?`

	_, err := database.ExecRebound(r.db, query, snp.SeqNumber, snp.RocketType, snp.Speed, snp.Mission, snp.ExplodedReason, snp.Id.String())

	return err
}

func (r *DBSnapshotRepository) LoadAll() []*domain.RocketAggregate {
	rows, err := r.db.Query(`
		SELECT rocket_id, seq_number, type, speed, mission, exploded_reason
		FROM snapshots
		order by rocket_id asc
	`)

	if err != nil {
		return nil
	}

	var results []*domain.RocketAggregate

	for rows.Next() {
		result := domain.NewRocketAggregate()
		err := rows.Scan(&result.Id, &result.SeqNumber, &result.RocketType, &result.Speed, &result.Mission, &result.ExplodedReason)
		if err != nil {
			return nil
		}
		results = append(results, result)
	}

	return results
}
