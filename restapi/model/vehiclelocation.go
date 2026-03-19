package model

import (
	"time"
)

type VehicleLocation struct {
	ID        uint      `gorm:"primaryKey"`
	VehicleId string    `json:"vehicle_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}
