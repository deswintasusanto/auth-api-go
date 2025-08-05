package main

import (
	"api-my-project/internal/domain/auth/handler"
	"api-my-project/internal/domain/auth/repository"
	"api-my-project/internal/domain/auth/service"
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=my_project sslmode=disable")
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Database unreachable:", err)
	}
	log.Println("✅ Connected to PostgreSQL database")

	defer db.Close()

	r := gin.Default()

	repo := repository.NewAuthRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	api := r.Group("/api")
	{
		api.POST("/register", h.Register)
		api.POST("/login", h.Login)
	}

	log.Println("🚀 Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
