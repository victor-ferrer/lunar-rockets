package internal

import (
	"log"
	database "lunar_rockets/infrastructure/database"
	"lunar_rockets/internal/api/config"
	"lunar_rockets/internal/api/handlers"
	"lunar_rockets/internal/repository"
	"lunar_rockets/internal/snapshot"

	"github.com/jmoiron/sqlx"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type Service struct{}

func (s *Service) Start() {

	app := fiber.New()
	app.Use(logger.New())

	config := config.NewConfig()

	db := newDb(config)
	defer db.Close()

	msgRepo := repository.NewDBMessageRepository(db)
	snapshotRepo := repository.NewDBSnapshotRepository(db)

	snapshotMgr := snapshot.NewSnapshotManager(snapshotRepo, msgRepo)

	msgHandler := handlers.NewMessageHandler(msgRepo, *snapshotMgr)
	rocketHandler := handlers.NewRocketHandler(snapshotRepo)

	app.Post("/messages", msgHandler.HandlePostMessage)

	grp := app.Group("/rockets")
	grp.Get("/", rocketHandler.HandleGetAll)
	grp.Get("/:id", rocketHandler.HandleGetRocketByID)

	app.Listen(":8080")
}

func newDb(config *config.Config) *sqlx.DB {
	db, err := database.ConnectAndInitDB(config)
	if err != nil {
		log.Fatal("connecting to database: %w", err)
	}
	return db
}
