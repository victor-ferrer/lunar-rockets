package e2e

import (
	"encoding/json"
	"lunar_rockets/internal/api/model"
	"time"

	"github.com/google/uuid"
)

type RocketOption func(model.RocketMessage) model.RocketMessage

type RocketAggregateOption func(model.RocketAggregate) model.RocketAggregate

func WithMessageNumber(num int) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {
		m.Metadata.MessageNumber = num
		return m
	}
}

func WithRocketID(id uuid.UUID) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {
		m.Metadata.Channel = id
		return m
	}
}

func WithMessageType(typeStr string) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {
		m.Metadata.MessageType = typeStr
		return m
	}
}

func WithTimeSent(time time.Time) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {
		m.Metadata.MessageTime = time
		return m
	}
}

func WithRocketInitialSpeed(speed int32) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketLaunchedPayload
		json.Unmarshal(m.Payload, &payload)

		payload.LaunchSpeed = speed
		m.Payload, _ = json.Marshal(payload)
		return m

	}
}

func WithRocketType(rocketType string) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketLaunchedPayload
		json.Unmarshal(m.Payload, &payload)

		payload.Type = rocketType
		m.Payload, _ = json.Marshal(payload)
		return m

	}
}

func WithRocketMission(mission string) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketLaunchedPayload
		json.Unmarshal(m.Payload, &payload)

		payload.Mission = mission
		m.Payload, _ = json.Marshal(payload)
		return m

	}
}

func WithRocketSpeedIncreasedBy(by int32) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketSpeedIncreasedPayload
		json.Unmarshal(m.Payload, &payload)

		payload.By = by
		m.Payload, _ = json.Marshal(payload)
		return m

	}
}

func WithRocketSpeedDecreasedBy(by int32) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketSpeedDecrasedPayload
		json.Unmarshal(m.Payload, &payload)

		payload.By = by
		m.Payload, _ = json.Marshal(payload)
		return m
	}
}

func WithRocketExplodedReason(reason string) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketExploded
		json.Unmarshal(m.Payload, &payload)

		payload.Reason = reason
		m.Payload, _ = json.Marshal(payload)
		return m

	}
}

func WithRocketMissionChangedTo(mission string) RocketOption {
	return func(m model.RocketMessage) model.RocketMessage {

		var payload model.RocketMissionChanged
		json.Unmarshal(m.Payload, &payload)

		payload.Mission = mission
		m.Payload, _ = json.Marshal(payload)
		return m

	}
}

func WithRocketAggregateID(id uuid.UUID) RocketAggregateOption {
	return func(r model.RocketAggregate) model.RocketAggregate {
		r.Id = id
		return r
	}
}
func WithRocketAggregateSpeed(speed int) RocketAggregateOption {
	return func(r model.RocketAggregate) model.RocketAggregate {
		r.Speed = speed
		return r
	}
}

func WithRocketAggregateSecuenceNumber(num int64) RocketAggregateOption {
	return func(r model.RocketAggregate) model.RocketAggregate {
		r.SeqNumber = num
		return r
	}
}

func WithRocketAggregateType(typeStr string) RocketAggregateOption {
	return func(r model.RocketAggregate) model.RocketAggregate {
		r.RocketType = typeStr
		return r
	}
}
func WithRocketAggregateMission(mission string) RocketAggregateOption {
	return func(r model.RocketAggregate) model.RocketAggregate {
		r.Mission = mission
		return r
	}
}

func WithRocketAggregateExplodedReason(reason string) RocketAggregateOption {
	return func(r model.RocketAggregate) model.RocketAggregate {
		r.ExplodedReason = reason
		return r
	}
}
