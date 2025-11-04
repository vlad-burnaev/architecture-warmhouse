package main

import (
	"context"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type TemperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	router.GET("/temperature", getTemperatureByLocation)
	router.GET("/temperature/:sensorID", getTemperatureBySensorID)

	srv := &http.Server{
		Addr:    getEnv("PORT", ":8081"),
		Handler: router,
	}

	go func() {
		log.Printf("Temperature API starting on %s\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v\n", err)
	}

	log.Println("Server exited properly")
}

func getTemperatureByLocation(c *gin.Context) {
	location := c.Query("location")
	sensorID := ""

	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "location parameter is required",
		})
		return
	}

	switch location {
	case "Living Room":
		sensorID = "1"
	case "Bedroom":
		sensorID = "2"
	case "Kitchen":
		sensorID = "3"
	default:
		sensorID = "0"
	}

	response := generateTemperatureResponse(sensorID, location)
	c.JSON(http.StatusOK, response)
}

func getTemperatureBySensorID(c *gin.Context) {
	sensorID := c.Param("sensorID")
	location := ""

	switch sensorID {
	case "1":
		location = "Living Room"
	case "2":
		location = "Bedroom"
	case "3":
		location = "Kitchen"
	default:
		location = "Unknown"
	}

	response := generateTemperatureResponse(sensorID, location)
	c.JSON(http.StatusOK, response)
}

func generateTemperatureResponse(sensorID, location string) TemperatureResponse {
	temperature := 15.0 + rand.Float64()*15.0
	temperature = float64(int(temperature*10)) / 10

	return TemperatureResponse{
		Value:       temperature,
		Unit:        "°C",
		Timestamp:   time.Now(),
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: "Temperature sensor in " + location,
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

