package domain

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type RocketAggregate struct {
	Id             uuid.UUID `json:"rocket_id"`
	SeqNumber      int64     `json:"seq_number"`
	RocketType     string    `json:"rocket_type"`
	Speed          int64     `json:"speed"`
	Mission        string    `json:"mission"`
	ExplodedReason string    `json:"exploded_reason,omitempty"`
}

func NewRocketAggregate() *RocketAggregate {
	return &RocketAggregate{}
}

func (agg *RocketAggregate) Apply(msg RocketMessage) error {

	if agg.Id != msg.Metadata.Channel {
		return fmt.Errorf("can not appy event belonging to a different aggregate")
	}

	if agg.SeqNumber+1 != int64(msg.Metadata.MessageNumber) {
		return fmt.Errorf("can not apply event with version %d on aggregate with version %d", agg.SeqNumber, msg.Metadata.MessageNumber)
	}

	agg.SeqNumber = int64(msg.Metadata.MessageNumber)

	switch msg.Metadata.MessageType {
	case ROCKET_LAUNCHED:
		{
			var payload RocketLaunchedPayload
			err := json.Unmarshal([]byte(msg.Payload), &payload)
			if err != nil {
				return err
			}
			agg.RocketType = payload.Type
			agg.Speed = int64(payload.LaunchSpeed)
			agg.Mission = payload.Mission
			break
		}
	case ROCKET_SPEED_INCREASED:
		{
			var payload RocketSpeedIncreasedPayload
			err := json.Unmarshal([]byte(msg.Payload), &payload)
			if err != nil {
				return err
			}
			agg.Speed += int64(payload.By)
			break
		}
	case ROCKET_SPEED_DECREASED:
		{
			var payload RocketSpeedDecrasedPayload
			err := json.Unmarshal([]byte(msg.Payload), &payload)
			if err != nil {
				return err
			}
			agg.Speed -= int64(payload.By)
			break
		}
	case ROCKET_EXPLODED:
		{
			var payload RocketExploded
			err := json.Unmarshal([]byte(msg.Payload), &payload)
			if err != nil {
				return err
			}
			agg.ExplodedReason = payload.Reason
			break
		}
	case ROCKET_MISSION_CHANGED:
		{
			var payload RocketMissionChanged
			err := json.Unmarshal([]byte(msg.Payload), &payload)
			if err != nil {
				return err
			}
			agg.Mission = payload.Mission
			break
		}
	default:
		return fmt.Errorf("unknown message type: %s", msg.Metadata.MessageType)

	}
	return nil
}
