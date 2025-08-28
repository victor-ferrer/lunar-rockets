package handlers

import (
	"encoding/json"
	"lunar_rockets/internal/api/model"
	"lunar_rockets/internal/domain"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RocketHandler struct {
	repo SnapshotRepository
}

type SnapshotRepository interface {
	LoadByID(id uuid.UUID) (*domain.RocketAggregate, error)
	LoadAll() []*domain.RocketAggregate
}

func NewRocketHandler(repo SnapshotRepository) *RocketHandler {
	return &RocketHandler{
		repo: repo,
	}
}

func (r *RocketHandler) HandleGetAll(c *fiber.Ctx) error {

	rockets := r.repo.LoadAll()

	modelRockets := make([]*model.RocketAggregate, 0, len(rockets))
	for _, rocket := range rockets {
		modelRockets = append(modelRockets, model.ConvertToModel(rocket))
	}

	bytes, err := json.Marshal(modelRockets)

	if err != nil {
		c.SendStatus(500)
		return err
	}

	c.SendString(string(bytes))
	return nil
}

func (r *RocketHandler) HandleGetRocketByID(c *fiber.Ctx) error {

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return err
	}

	rocketSnapshot, err := r.repo.LoadByID(id)

	if err != nil {
		c.SendStatus(404)
		return nil
	}

	bytes, err := json.Marshal(model.ConvertToModel(rocketSnapshot))

	if err != nil {
		c.SendStatus(500)
		return err
	}

	c.SendString(string(bytes))

	return nil

}
