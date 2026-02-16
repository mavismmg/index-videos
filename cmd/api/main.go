package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	handlers "streaming/internal/handlers"
	middlewarepkg "streaming/internal/handlers/middleware"
	dlimpl "streaming/internal/infra/downloader"
	queueimpl "streaming/internal/infra/queue"
	repoimpl "streaming/internal/infra/repository"
	transimpl "streaming/internal/infra/transcriber"
	workerpkg "streaming/internal/infra/worker"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded")
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repoimpl.NewPostgresJobRepository(db)
	q := queueimpl.NewRedisQueue(redisClient, "download_queue")
	d := dlimpl.NewYTDLPDownloader()

	// start worker
	ctx := context.Background()
	go workerpkg.StartDownloadWorker(ctx, q, d)

	r := gin.Default()

	tr := transimpl.NewWhisperTranscriber("base", "")
	if tr == nil {
		tr = transimpl.NewNoopTranscriber()
	}

	// register handlers
	// register middleware
	r.Use(middlewarepkg.RequestLogger())

	jobHandler := handlers.NewJobHandler(repo)
	jobHandler.RegisterRoutes(r)

	downloadHandler := handlers.NewDownloadHandler(q)
	downloadHandler.RegisterRoutes(r)

	videoHandler := handlers.NewVideoHandler(repo, tr)
	videoHandler.RegisterRoutes(r)

	r.SetTrustedProxies([]string{"127.0.0.1"})
	r.Run(":8080")
}
