package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"live-polling-tool/internal/config"
	"live-polling-tool/internal/handlers"
	"live-polling-tool/internal/middleware"
	"live-polling-tool/internal/realtime"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	app, err := config.New(ctx, cfg)
	if err != nil {
		log.Fatalf("startup failed: %v", err)
	}

	hub := realtime.NewHub(app.Redis, cfg.CORSOrigins)
	go hub.Run(ctx)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	auth := &handlers.AuthHandler{App: app}
	polls := &handlers.PollHandler{App: app}
	votes := &handlers.VoteHandler{App: app, Hub: hub}
	required := middleware.Auth(cfg.JWTSecret)
	optional := middleware.OptionalAuth(cfg.JWTSecret)

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	api := r.Group("/api")
	{
		api.POST("/auth/register", auth.Register)
		api.POST("/auth/login", auth.Login)
		api.GET("/auth/me", required, auth.GetCurrentUser)

		api.POST("/polls", required, polls.CreatePoll)
		api.GET("/my/polls", required, polls.GetMyPolls)
		api.PATCH("/polls/:id/status", required, polls.TogglePollStatus)
		api.DELETE("/polls/:id", required, polls.DeletePoll)

		api.GET("/polls/:id", optional, polls.GetPollByID)
		api.POST("/polls/:id/vote", optional, votes.CastVote)
	}
	r.GET("/ws/polls/:id", votes.Stream)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(sctx)
	app.Close(sctx)
}
