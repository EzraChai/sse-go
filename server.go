package main

import (
	"encoding/json"
	"math/rand/v2"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Message struct {
	BusId string `json:"bus_id"`
	RouteId string `json:"route_id"`
	Latitude float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}


func main(){

	latMin := 5.3473
	latMax := 5.3673
	lonMin := 100.2871
	lonMax := 100.3102

	busIDs := []string{"B1", "B2", "B3", "B4", "B5"}
	routeIds := []string{"A", "B", "C", "D", "E"}
	router := gin.Default()
	router.Use(cors.New(cors.Config{
	AllowOrigins: []string{"*"}, // your Svelte dev URL
	AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
	AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
	ExposeHeaders:    []string{"Content-Length"},
	AllowCredentials: true,
	}))
	router.GET("/api/v1/sse", func (c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Flush()

		for {
			messages := make([]Message ,10)
			for i := 0; i < 10; i++ {
				messages[i] = Message{
					BusId: busIDs[i % len(busIDs)], // random bus ID
					RouteId: routeIds[i % len(busIDs)], // random route ID
					Latitude:  latMin + rand.Float64()*(latMax-latMin),  // random near USM
					Longitude: lonMin + rand.Float64()*(lonMax-lonMin),
				}
			}
			jsonData, _ := json.Marshal(messages)
			c.Writer.Write([]byte("data: " + string(jsonData) + "\n\n"))
			c.Writer.Flush() // Ensure the event is sent immediately
			// Simulate a delay to mimic real-time updates
			// In a real application, you might wait for an event or data change
			// Here we use a simple sleep for demonstration purposes
			time.Sleep(2 * time.Second)
		}
	})

	router.Run()
}