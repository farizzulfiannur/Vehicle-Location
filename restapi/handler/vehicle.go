package handler

import (
	"net/http"
	"strconv"
	"vehicle-location/restapi/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var Db *gorm.DB

func GetVehicleLocation(c *gin.Context) {
	vehicleID := c.Param("vehicle_id")

	var location model.VehicleLocation
	err := Db.Where("vehicle_id = ?", vehicleID).
		Order("timestamp desc").
		First(&location).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Location not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"vehicle_id": location.VehicleId,
		"latitude":   location.Latitude,
		"longitude":  location.Longitude,
		"timestamp":  location.Timestamp.Unix(),
	})
}

func GetAllVehicle(c *gin.Context) {
	VehicleId := c.Param("vehicle_id")
	var locations []model.VehicleLocation

	err := Db.Where("vehicle_id = ?", VehicleId).Find(&locations).Error
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch vehicle locations"})
		return
	}
	var result []gin.H
	for _, loc := range locations {
		result = append(result, gin.H{
			"vehicle_id": loc.VehicleId,
			"latitude":   loc.Latitude,
			"longitude":  loc.Longitude,
			"timestamp":  loc.Timestamp.Unix(),
		})
	}

	c.JSON(200, result)
}

func GetVehicleHistory(c *gin.Context) {
	VehicleId := c.Param("vehicle_id")

	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start and end query parameters are required"})
		return
	}

	startUnix, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start timestamp"})
		return
	}

	endUnix, err := strconv.ParseInt(endStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end timestamp"})
		return
	}

	var locations []model.VehicleLocation
	query := `
		SELECT id, vehicle_id, latitude, longitude, timestamp
		FROM vehicle_locations
		WHERE vehicle_id = ?
		  AND EXTRACT(EPOCH FROM timestamp) BETWEEN ? AND ?
		ORDER BY timestamp ASC
	`
	err = Db.Raw(query, VehicleId, startUnix, endUnix).Scan(&locations).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []gin.H
	for _, loc := range locations {
		response = append(response, gin.H{
			"id":         loc.ID,
			"vehicle_id": loc.VehicleId,
			"latitude":   loc.Latitude,
			"longitude":  loc.Longitude,
			"unix_ts":    loc.Timestamp.Unix(),
		})
	}

	c.JSON(http.StatusOK, response)
}
