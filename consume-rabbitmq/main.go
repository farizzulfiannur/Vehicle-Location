package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type GeofenceEvent struct {
	VehicleID string `json:"vehicle_id"`
	Event     string `json:"event"`
	Location  struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
	Timestamp int64 `json:"timestamp"`
}

// retry connection
func connectRabbitMQ(url string) *amqp.Connection {
	var conn *amqp.Connection
	var err error

	for {
		conn, err = amqp.Dial(url)
		if err == nil {
			fmt.Println("Connected to RabbitMQ")
			return conn
		}

		fmt.Println("Waiting RabbitMQ...", err)
		time.Sleep(2 * time.Second)
	}
}

func main() {
	fmt.Println("*Starting Consumer...")

	for {
		conn := connectRabbitMQ("amqp://guest:guest@rabbitmq:5672/")

		ch, err := conn.Channel()
		if err != nil {
			log.Println("Channel error:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		err = ch.ExchangeDeclare(
			"fleet.events",
			"direct",
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			log.Println("Exchange error:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		_, err = ch.QueueDeclare(
			"geofence_alerts",
			true,
			false,
			false,
			false,
			amqp.Table{"x-queue-type": "quorum"},
		)
		if err != nil {
			log.Println("Queue declare error:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		err = ch.QueueBind(
			"geofence_alerts",
			"geofence_alerts",
			"fleet.events",
			false,
			nil,
		)
		if err != nil {
			log.Println("Bind error:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		msgs, err := ch.Consume(
			"geofence_alerts",
			"",
			false,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			log.Println("Consume error:", err)
			time.Sleep(2 * time.Second)
			continue
		}

		fmt.Println("*Consumer ready...")

		// monitor connection close
		closeChan := make(chan *amqp.Error)
		conn.NotifyClose(closeChan)

		go func() {
			for d := range msgs {
				var event GeofenceEvent

				err := json.Unmarshal(d.Body, &event)
				if err != nil {
					log.Println("Unmarshal error:", err)
					d.Nack(false, true)
					continue
				}

				fmt.Printf("**EVENT: %s | Vehicle %s (%.6f, %.6f)\n",
					event.Event,
					event.VehicleID,
					event.Location.Latitude,
					event.Location.Longitude,
				)

				d.Ack(false)
			}
		}()

		// tunggu disconnect
		errClose := <-closeChan
		log.Println("Connection lost:", errClose)

		ch.Close()
		conn.Close()

		time.Sleep(2 * time.Second)
	}
}
