package internal

import (
	"github.com/Elijah57/light-hub/internal/meter"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB) *mux.Router {

	r := mux.NewRouter()

	// Initialize meter components
	meterRepo := meter.NewMeterRepository(db)
	meterService := meter.NewMeterService(meterRepo)
	meterHandler := meter.NewMeterHandler(meterService)

	// Register meter routes
	meter.SetupMeterRoutes(r, meterHandler)

	return r
}
