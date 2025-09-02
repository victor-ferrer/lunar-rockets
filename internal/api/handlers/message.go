package handlers

import (
	"fmt"
	"lunar_rockets/internal/api/model"
	"lunar_rockets/internal/repository"
	"lunar_rockets/internal/snapshot"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type MessageHandler struct {
	repo         repository.MessageRepository
	snapshotMngr snapshot.SnapshotManager
}

type SnapshotManager interface {
	EventCreated(evt model.RocketMessage)
}

func NewMessageHandler(repo repository.MessageRepository, snp snapshot.SnapshotManager) *MessageHandler {
	return &MessageHandler{
		repo:         repo,
		snapshotMngr: snp,
	}
}

func (h *MessageHandler) HandlePostMessage(c *fiber.Ctx) error {
	c.Accepts("json", "text")
	var msg model.RocketMessage
	if err := c.BodyParser(&msg); err != nil {
		// Does it make sense to answer 400 to a rocket millions of kms away?
		c.SendStatus(400)
		return fmt.Errorf("Invalid request body: %v", err)
	}

	event := model.ConvertToDomain(msg)
	err := h.repo.Save(*event)

	if err != nil {
		// FIXME after moving to PostgreSQL we should reconsider this,
		// Probably a typed error would be better
		if strings.Contains(strings.ToLower(err.Error()), "unique constraint") {
			c.SendStatus(409)
			return nil
		} else {
			c.SendStatus(500)
			return err
		}

	}

	go h.snapshotMngr.EventCreated(*event)

	c.SendStatus(200)
	return nil

}
