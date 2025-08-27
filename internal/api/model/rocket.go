package model

import (
	"lunar_rockets/internal/domain"

	"github.com/google/uuid"
)

type RocketAggregate struct {
	Id             uuid.UUID `json:"rocket_id"`
	SeqNumber      int64     `json:"seq_number"`
	Speed          int       `json:"speed"`
	RocketType     string    `json:"type"`
	Mission        string    `json:"mission"`
	ExplodedReason string    `json:"exploded_reason"`
}

func ConvertToModel(agg *domain.RocketAggregate) *RocketAggregate {

	if agg == nil {
		return nil
	}

	return &RocketAggregate{
		Id:             agg.Id,
		SeqNumber:      agg.SeqNumber,
		Speed:          int(agg.Speed),
		RocketType:     agg.RocketType,
		Mission:        agg.Mission,
		ExplodedReason: agg.ExplodedReason,
	}

}
