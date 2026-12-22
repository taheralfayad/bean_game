package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/taheralfayad/bean_game/backend/internal/bean"
	blobss3 "github.com/taheralfayad/bean_game/backend/internal/blobs/s3"
	"github.com/taheralfayad/bean_game/backend/internal/config"
	"github.com/taheralfayad/bean_game/backend/internal/db"
	"github.com/taheralfayad/bean_game/backend/internal/deck"
	"github.com/taheralfayad/bean_game/backend/internal/game"
	"github.com/taheralfayad/bean_game/backend/internal/gameevents"
	"github.com/taheralfayad/bean_game/backend/internal/gamevariant"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()

	database, err := db.Open(ctx, cfg.DB)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer database.Close()

	blobStorage := blobss3.New(cfg.Files)
	if err := blobStorage.EnsureBucket(ctx); err != nil {
		log.Fatalf("ensure blobs bucket: %v", err)
	}

	gameEventsBroker := gameevents.NewBroker()

	tokens, err := game.NewTokens(cfg.Auth.Secret, cfg.Auth.TTL)
	if err != nil {
		log.Fatalf("create token manager: %v", err)
	}

	authenticator := game.NewAuthenticator(tokens)

	beanService := bean.NewService(bean.NewStore(database), blobStorage, cfg.Files.MaxUploadBytes)

	beanHandler := bean.NewHandler(beanService)

	deckService := deck.NewService(deck.NewStore(database))

	deckHandler := deck.NewHandler(deckService)

	gameVariantService := gamevariant.NewService(gamevariant.NewStore(database))

	gamevariantHandler := gamevariant.NewHandler(
		gameVariantService,
	)

	gameHandler := game.NewHandler(
		game.NewService(game.NewStore(database), gameVariantService, deckService, beanService, gameEventsBroker, tokens),
		authenticator,
	)

	gameeventsHandler := gameevents.NewHandler(
		gameEventsBroker,
	)

	r := gin.Default()
	beanHandler.Register(r)
	deckHandler.Register(r)
	gamevariantHandler.Register(r)
	gameHandler.Register(r)
	gameeventsHandler.Register(r)

	if err := r.Run(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
