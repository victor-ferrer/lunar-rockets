package model

import (
	"encoding/json"
	"lunar_rockets/internal/domain"
	"time"

	"github.com/google/uuid"
)

type Metadata struct {
	Channel       uuid.UUID `json:"channel"`
	MessageNumber int       `json:"messageNumber"`
	MessageType   string    `json:"messageType"`
	MessageTime   time.Time `json:"messageTime"`
}

type RocketMessage struct {
	Metadata Metadata        `json:"metadata"`
	Payload  json.RawMessage `json:"message"`
}

type RocketLaunchedPayload struct {
	Type        string `json:"type"`
	LaunchSpeed int32  `json:"launchSpeed"`
	Mission     string `json:"mission"`
}

type RocketSpeedIncreasedPayload struct {
	By int32 `json:"by"`
}

type RocketSpeedDecrasedPayload struct {
	By int32 `json:"by"`
}

type RocketExploded struct {
	Reason string `json:"reason"`
}

type RocketMissionChanged struct {
	Mission string `json:"mission"`
}

func ConvertToDomain(msg RocketMessage) *domain.RocketMessage {

	event := &domain.RocketMessage{
		Metadata: domain.Metadata(msg.Metadata),
		Payload:  string(msg.Payload),
	}

	return event

}
