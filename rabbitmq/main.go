package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Model kendaraan
type VehicleLocation struct {
	ID        int
	VehicleID string
	Lat       float64
	Lon       float64
	Timestamp float64
}

type GeofenceEvent struct {
	VehicleID string `json:"vehicle_id"`
	Event     string `json:"event"`
	Location  struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
	Timestamp int64 `json:"timestamp"`
}

// Haversine formula (meter)
func distance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

// Tracking status kendaraan (true = di dalam radius)
var vehicleStatus = map[string]bool{}

func connectRabbitMQ(url string) *amqp.Connection {
	var conn *amqp.Connection
	var err error

	for {
		conn, err = amqp.Dial(url)
		if err == nil {
			fmt.Println("Connected to RabbitMQ")
			return conn
		}

		fmt.Println("RabbitMQ not ready, retrying...", err)
		time.Sleep(2 * time.Second)
	}
}

func main() {
	// pusat geofence
	targetLat := -6.200000
	targetLon := 106.816666
	radius := 50.0 // meter

	// PostgreSQL
	connStr := "host=db port=5432 user=root password=password dbname=vehicle_fariz sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	failOnError(err, "DB connection error")
	defer db.Close()

	conn := connectRabbitMQ("amqp://guest:guest@rabbitmq:5672/")
	defer conn.Close()

	var ch *amqp.Channel

	for {
		ch, err = conn.Channel()
		if err == nil {
			break
		}
		fmt.Println("⏳ Waiting channel...", err)
		time.Sleep(1 * time.Second)
	}
	defer ch.Close()

	// Exchange & queue
	err = ch.ExchangeDeclare("fleet.events", "direct", true, false, false, false, nil)
	failOnError(err, "Exchange declare error")

	q, err := ch.QueueDeclare(
		"geofence_alerts",
		true,
		false,
		false,
		false,
		amqp.Table{"x-queue-type": "quorum"},
	)
	failOnError(err, "Queue declare error")

	err = ch.QueueBind(q.Name, "geofence_alerts", "fleet.events", false, nil)
	failOnError(err, "Queue bind error")

	fmt.Println("....Monitoring vehicles for ENTER geofence...")

	lastChecked := float64(time.Now().Add(-1 * time.Minute).Unix())

	for {
		rows, err := db.Query(`
			SELECT id, vehicle_id, latitude, longitude, EXTRACT(EPOCH FROM timestamp)
			FROM vehicle_locations
			WHERE EXTRACT(EPOCH FROM timestamp) > $1
		`, lastChecked)
		failOnError(err, "Query error")

		maxTimestamp := lastChecked

		for rows.Next() {
			var v VehicleLocation
			err := rows.Scan(&v.ID, &v.VehicleID, &v.Lat, &v.Lon, &v.Timestamp)
			failOnError(err, "Scan error")

			// hitung jarak ke geofence
			jarak := distance(targetLat, targetLon, v.Lat, v.Lon)
			fmt.Printf("Vehicle %s jarak: %.2f meter\n", v.VehicleID, jarak)

			inside := jarak <= radius
			prevInside, exists := vehicleStatus[v.VehicleID]

			// ONLY ENTER (masuk radius)
			if (!exists && inside) || (exists && !prevInside && inside) {
				event := GeofenceEvent{
					VehicleID: v.VehicleID,
					Event:     "geofence_entry",
					Timestamp: int64(v.Timestamp),
				}
				event.Location.Latitude = v.Lat
				event.Location.Longitude = v.Lon

				jsonData, _ := json.Marshal(event)

				err = ch.Publish(
					"fleet.events",
					"geofence_alerts",
					false,
					false,
					amqp.Publishing{
						ContentType: "application/json",
						Body:        jsonData,
					},
				)

				if err != nil {
					log.Println("Publish error:", err)
				}

				// fmt.Println("**ENTER ALERT SENT:", string(jsonData))
				fmt.Println(string(jsonData))
			}

			// update status kendaraan
			vehicleStatus[v.VehicleID] = inside

			if v.Timestamp > maxTimestamp {
				maxTimestamp = v.Timestamp
			}
		}

		rows.Close()
		lastChecked = maxTimestamp

		time.Sleep(1 * time.Second)
	}
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}
