package internal

import (
	"log"
	"lunar_rockets/infrastructure/sqllite"
	"lunar_rockets/internal/api/handlers"
	"lunar_rockets/internal/repository"
	"lunar_rockets/internal/snapshot"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	_ "github.com/mattn/go-sqlite3"
)

type Service struct{}

func (s *Service) Start() {

	app := fiber.New()
	app.Use(logger.New())

	db, err := sqllite.ConnectAndInitDB()
	if err != nil {
		log.Fatal("connecting to database: %w", err)
	}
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
