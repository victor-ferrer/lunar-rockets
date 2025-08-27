package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	ROCKET_LAUNCHED        = "RocketLaunched"
	ROCKET_SPEED_INCREASED = "RocketSpeedIncreased"
	ROCKET_SPEED_DECREASED = "RocketSpeedDecreased"
	ROCKET_EXPLODED        = "RocketExploded"
	ROCKET_MISSION_CHANGED = "RocketMissionChanged"
)

type Metadata struct {
	Channel       uuid.UUID `json:"channel"`
	MessageNumber int       `json:"messageNumber"`
	MessageType   string    `json:"messageType"`
	MessageTime   time.Time `json:"messageTime"`
}

type RocketMessage struct {
	Metadata Metadata `json:"metadata"`
	Payload  string   `json:"message"`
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
