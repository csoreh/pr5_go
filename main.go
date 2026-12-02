package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"incident-tracker/internal/incident"
	"incident-tracker/internal/storage"
)

func main() {
	db, err := storage.Open()
	if err != nil {
		log.Fatalf("база даних: %v", err)
	}
	if err := db.AutoMigrate(&incident.Incident{}); err != nil {
		log.Fatalf("міграція: %v", err)
	}
	log.Println("PostgreSQL підключено, таблиця incidents готова")

	router := gin.Default()
	router.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := router.Group("/api/v1")
	incident.NewHandler(db).Register(api)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
