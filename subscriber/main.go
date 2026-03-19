package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/jackc/pgx/v5"
)

type vehicle_location struct {
	VehicleId string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

var db *pgx.Conn

func insertLocation(loc vehicle_location) error {
	ts := time.Unix(loc.Timestamp, 0)
	sql := `INSERT INTO vehicle_locations(vehicle_id,latitude,longitude,timestamp) values ($1, $2, $3, $4)`
	_, err := db.Exec(context.Background(), sql, loc.VehicleId, loc.Latitude, loc.Longitude, ts)
	return err
}

func onMessageReceived(client mqtt.Client, message mqtt.Message) {
	fmt.Printf("\nTopic: %s\n", message.Topic())

	var loc vehicle_location
	err := json.Unmarshal(message.Payload(), &loc)
	if err != nil {
		log.Printf("Error parsing JSON: %v\n", err)
		return
	}

	jsonData, _ := json.MarshalIndent(loc, "", "  ")
	fmt.Println(string(jsonData))

	err = insertLocation(loc)
	if err != nil {
		log.Printf("Error Inserting to DB : %v\n", err)
	} else {
		fmt.Println("Data inserted to Database Successfully")
	}
}

func main() {
	var err error
	// db, err = pgx.Connect(context.Background(), "postgres://postgres:admin@localhost:5432/vehicle_fariz"
	for i := 0; i < 10; i++ {
		db, err = pgx.Connect(
			context.Background(),
			"postgres://root:password@db:5432/vehicle_fariz?sslmode=disable",
		)

		if err == nil {
			err = db.Ping(context.Background())
		}

		if err == nil {
			log.Println("Connected to database")
			break
		}

		log.Println("Waiting for database...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Unable to connect to DB after retries: %v", err)
	}
	defer db.Close(context.Background())

	topic := "/fleet/vehicle/+/location"

	opts := mqtt.NewClientOptions()
	// opts.AddBroker("tcp://localhost:1883")
	opts.AddBroker("tcp://mqtt-broker:1883")
	opts.SetClientID(fmt.Sprintf("go-subscriber-%d", os.Getpid()))
	opts.SetCleanSession(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(fmt.Errorf("Error connecting: %w", token.Error()))
	}

	if token := client.Subscribe(topic, 0, onMessageReceived); token.Wait() && token.Error() != nil {
		panic(fmt.Errorf("Error subscribing: %w", token.Error()))
	}

	fmt.Println("Subscribed to topic:", topic)

	// Wait to signal shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	client.Unsubscribe(topic)
	client.Disconnect(250)
}
