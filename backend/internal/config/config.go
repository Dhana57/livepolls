package config

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Config struct {
	Port        string
	MongoURI    string
	MongoDB     string
	RedisURL    string
	JWTSecret   string
	CORSOrigins []string
}

// App bundles the shared infrastructure clients.
type App struct {
	Cfg   Config
	Mongo *mongo.Client
	DB    *mongo.Database
	Redis *redis.Client
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func Load() Config {
	_ = godotenv.Load() // optional: real env vars win in production
	origins := []string{}
	for _, o := range strings.Split(getenv("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return Config{
		Port:        getenv("PORT", "8080"),
		MongoURI:    getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:     getenv("MONGO_DB", "livepolls"),
		RedisURL:    getenv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:   getenv("JWT_SECRET", "dev-secret-change-me"),
		CORSOrigins: origins,
	}
}

// New connects to MongoDB and Redis and makes sure indexes exist.
func New(ctx context.Context, cfg Config) (*App, error) {
	// MongoDB driver v2: Connect takes no context.
	mc, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}
	pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := mc.Ping(pctx, nil); err != nil {
		return nil, fmt.Errorf("mongo ping: %w", err)
	}

	// ParseURL handles both redis:// and rediss:// (TLS, e.g. Upstash).
	ropt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		ropt, err = redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return nil, fmt.Errorf("redis url: %w", err)
		}
	}
	rdb := redis.NewClient(ropt)
	if err := rdb.Ping(pctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	app := &App{Cfg: cfg, Mongo: mc, DB: mc.Database(cfg.MongoDB), Redis: rdb}
	if err := app.ensureIndexes(pctx); err != nil {
		return nil, fmt.Errorf("indexes: %w", err)
	}
	return app, nil
}

func (a *App) Users() *mongo.Collection { return a.DB.Collection("users") }
func (a *App) Polls() *mongo.Collection { return a.DB.Collection("polls") }
func (a *App) Votes() *mongo.Collection { return a.DB.Collection("votes") }

func (a *App) ensureIndexes(ctx context.Context) error {
	if _, err := a.Users().Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}
	if _, err := a.Votes().Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "pollId", Value: 1}, {Key: "voterKey", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}
	_, err := a.Polls().Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "creatorId", Value: 1}, {Key: "createdAt", Value: -1}},
	})
	return err
}

func (a *App) Close(ctx context.Context) {
	_ = a.Redis.Close()
	_ = a.Mongo.Disconnect(ctx)
}
