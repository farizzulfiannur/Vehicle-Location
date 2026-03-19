package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type vehicle_location struct {
	VehicleId string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

type vehicleState struct {
	lat     float64
	lng     float64
	heading float64
	speed   float64
}

// simpan state tiap kendaraan
var vehicleStates = map[string]*vehicleState{}

const targetLat = -6.200000
const targetLng = 106.816666

func generateMockLocation(vehicleID string) vehicle_location {
	if _, exists := vehicleStates[vehicleID]; !exists {
		// mulai dari luar radius (~100–150 meter dari pusat)
		offset := 0.001 // ~111 meter

		vehicleStates[vehicleID] = &vehicleState{
			lat:   targetLat + offset,
			lng:   targetLng + offset,
			speed: 5 + rand.Float64()*5,
		}
	}

	state := vehicleStates[vehicleID]
	dLat := targetLat - state.lat
	dLng := targetLng - state.lng

	distance := math.Sqrt(dLat*dLat + dLng*dLng)

	// normalisasi arah
	if distance != 0 {
		dLat /= distance
		dLng /= distance
	}

	// konversi speed ke derajat (~meter → degree)
	step := state.speed / 111000.0

	state.lat += dLat * step
	state.lng += dLng * step

	return vehicle_location{
		VehicleId: vehicleID,
		Latitude:  state.lat,
		Longitude: state.lng,
		Timestamp: time.Now().Unix(),
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	vehicleIDs := []string{"B123XY1", "B234XY2", "B345XY3"}

	opts := mqtt.NewClientOptions()
	// opts.AddBroker("tcp://localhost:1883")
	opts.AddBroker("tcp://mqtt-broker:1883")
	opts.SetClientID("go-publisher")

	client := mqtt.NewClient(opts)

	// connect
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(fmt.Errorf("error connecting: %w", token.Error()))
	}

	fmt.Println("Publisher connected, sending mock data...")

	for {
		for _, vid := range vehicleIDs {
			data := generateMockLocation(vid)

			topic := fmt.Sprintf("/fleet/vehicle/%s/location", vid)

			payload, err := json.Marshal(data)
			if err != nil {
				fmt.Println("Error marshal:", err)
				continue
			}

			token := client.Publish(topic, 0, false, payload)
			token.Wait()

			fmt.Println("Published to", topic, ":", string(payload))
		}
		time.Sleep(2 * time.Second)
	}
}
