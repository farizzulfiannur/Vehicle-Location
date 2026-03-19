package main

import (
	"log"
	"time"

	"vehicle-location/restapi/handler"
	"vehicle-location/restapi/model"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=db user=root password=password dbname=vehicle_fariz port=5432 sslmode=disable"

	var db *gorm.DB
	var err error

	// retry connection
	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			sqlDB, _ := db.DB()
			err = sqlDB.Ping()
		}

		if err == nil {
			log.Println("Connected to database")
			break
		}

		log.Println("Waiting for database...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		panic("Failed to connect database after retries")
	}

	handler.Db = db
	db.AutoMigrate(&model.VehicleLocation{})

	r := gin.Default()
	r.GET("/vehicle/:vehicle_id/location", handler.GetVehicleLocation)
	r.GET("/vehicle/:vehicle_id", handler.GetAllVehicle)
	r.GET("/vehicle/:vehicle_id/history", handler.GetVehicleHistory)
	r.Run(":8080")
}
