package handlers

import (
	"encoding/json"
	"lunar_rockets/internal/api/model"
	"lunar_rockets/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RocketHandler struct {
	repo *repository.SnapshotRepository
}

type RocketResponse struct {
	Channel    uuid.UUID `json:"channel"`
	Mission    string    `json:"mission"`
	Speed      string    `json:"speed"` //TODO numeric type
	Rockettype string    `json:"type"`
}

func NewRocketHandler(repo *repository.SnapshotRepository) *RocketHandler {
	return &RocketHandler{
		repo: repo,
	}
}

func (r *RocketHandler) HandleGetAll(c *fiber.Ctx) error {

	rockets := r.repo.LoadAll()

	bytes, err := json.Marshal(rockets)

	if err != nil {
		c.SendStatus(500)
		return err
	}

	c.SendString(string(bytes))
	return nil
}

func (r *RocketHandler) HandleGetRocketByID(c *fiber.Ctx) error {

	id, err := uuid.Parse(c.Query("id"))
	if err != nil {
		return err
	}

	rocketSnapshot, err := r.repo.LoadByID(id)

	if err != nil {
		c.SendStatus(404)
		return err
	}

	bytes, err := json.Marshal(model.ConvertToModel(rocketSnapshot))

	if err != nil {
		c.SendStatus(500)
		return err
	}

	c.SendString(string(bytes))

	return nil

}
