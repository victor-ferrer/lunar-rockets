package snapshot

import (
	"lunar_rockets/internal/domain"
	"lunar_rockets/internal/repository"

	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
)

type SnapshotManager struct {
	snapshotRepo SnapshotRepository
	msgRepo      repository.MessageRepository
}

type SnapshotRepository interface {
	LoadByID(id uuid.UUID) (*domain.RocketAggregate, error)
	Save(snp domain.RocketAggregate) error
	Update(snp domain.RocketAggregate) error
}

func NewSnapshotManager(snpRepo SnapshotRepository, msgRepo repository.MessageRepository) *SnapshotManager {

	return &SnapshotManager{
		snapshotRepo: snpRepo,
		msgRepo:      msgRepo,
	}
}

func (snpm *SnapshotManager) EventCreated(evt domain.RocketMessage) {
	id := evt.Metadata.Channel
	snapshot, err := snpm.snapshotRepo.LoadByID(id)
	if err != nil {
		// no snapshot found, create a new one if message number is 1
		if evt.Metadata.MessageNumber != 1 {
			return
		}
		snapshot = domain.NewRocketAggregate()
		snapshot.Id = id

		err = snapshot.Apply(evt)

		if err != nil {
			log.Errorf("applying event to snapshot: %v", err)
			return
		}

		err = snpm.snapshotRepo.Save(*snapshot)
		if err != nil {
			log.Errorf("saving snapshot: %v", err)
		}
		return
	} else {
		if int64(evt.Metadata.MessageNumber) == snapshot.SeqNumber+1 {
			err = snapshot.Apply(evt)
			if err != nil {
				log.Errorf("applying event to snapshot: %v", err)
				return
			}
			err = snpm.snapshotRepo.Update(*snapshot)
			if err != nil {
				log.Errorf("updating snapshot: %v", err)
			}
		}

		// Load all events after the snapshot and apply them
		events, err := snpm.msgRepo.LoadByRocketID(id, int(snapshot.SeqNumber))
		if err != nil {
			log.Errorf("loading messages for rocket %s: %v", id.String(), err)
			return
		}

		for _, e := range events {
			if snapshot.SeqNumber+1 != int64(e.Metadata.MessageNumber) {
				log.Warn("missing message [%d] detected for rocket %s: %v", snapshot.SeqNumber+1, id.String(), err)
				return
			}
			err = snapshot.Apply(e)
			if err != nil {
				log.Errorf("applying event to snapshot: %v", err)
				return
			}
		}
		err = snpm.snapshotRepo.Update(*snapshot)
		if err != nil {
			log.Errorf("updating snapshot: %v", err)
		}
	}

}

func (snpm *SnapshotManager) GetSnapshot(id uuid.UUID) (*domain.RocketAggregate, error) {

	return snpm.snapshotRepo.LoadByID(id)
}
