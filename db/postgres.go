package db

import (
	"fmt"
	"log"
	"os"

	"github.com/Elijah57/light-hub/internal/config"
	"github.com/Elijah57/light-hub/logger"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	gormLogger "gorm.io/gorm/logger"
)

func Models() []interface{} {
	return []interface{}{}
}

func DropVehiclePhotoColumn(db *gorm.DB) error {
	return db.Exec(`ALTER TABLE vehicles DROP COLUMN IF EXISTS vehicle_photo`).Error
}

func MakeMigrations(db *gorm.DB) {
	logger.Info("Running migrations ....")

	db.AutoMigrate(
		&SharedModel.Account{},
		&SharedModel.Business{},
		&SharedModel.Profile{},
		&SharedModel.Courier{},
		&SharedModel.Vehicle{},
		&SharedModel.CourierRating{},
		&SharedModel.RefreshToken{},
		// new
		&SharedModel.LedgerAccount{},
		&SharedModel.LedgerEntry{},
		&SharedModel.LedgerBalance{},
		&SharedModel.PaystackDVA{},
		&SharedModel.PaystackEvent{},
		&SharedModel.EscrowLedger{},

		// new
		&SharedModel.VerificationResult{},
	)
}

func CreateTables(db *gorm.DB) {
	modelsList := Models()
	for _, model := range modelsList {
		db.Migrator().CreateTable(model)
	}
}

func DropTables(db *gorm.DB) {
	models := Models()
	for _, model := range models {
		db.Migrator().DropTable(model)
	}
}

func seedSystemAccount(db *gorm.DB) {
	accounts := []SharedModel.LedgerAccount{
		{Type: string(enums.SystemPool), Currency: "NGN"},
		{Type: string(enums.SystemEscrow), Currency: "NGN"},
		{Type: string(enums.SystemRevenue), Currency: "NGN"},
	}

	for _, acc := range accounts {
		db.Clauses(clause.OnConflict{DoNothing: true}).Create(&acc)
		if acc.ID != uuid.Nil {
			bal := SharedModel.LedgerBalance{LedgerAccountID: acc.ID, Balance: 0}
			db.Clauses(clause.OnConflict{DoNothing: true}).Create(&bal)
		}
	}
}

func ConnectPostgreDB(cfg config.Config, loggedOpts ...bool) *gorm.DB {
	dsnTemplate := "host=%s user=%s password=%s dbname=%s port=%s TimeZone=%s"
	dbName := cfg.PostgresDB

	if cfg.Environment == "Testing" {
		dbName = cfg.PostgresDBTest
	}

	dsn := fmt.Sprintf(
		dsnTemplate,
		cfg.PostgresServer,
		cfg.PostgresUser,
		cfg.PostgresPassword,
		dbName,
		cfg.PostgresPort,
		"UTC",
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {

		log.Fatal("Failed to connect to the database! \n", err.Error())
		os.Exit(2)
	}

	logger.Info("connection to postgresDB successful")
	log.Println("Connected to the database successfully")

	if len(loggedOpts) == 0 {
		db.Logger = gormLogger.Default.LogMode(gormLogger.Info)
	} else {
		db.Logger = gormLogger.Default.LogMode(gormLogger.Silent)
	}

	log.Println("Running migrations ....")

	result := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";")

	if result.Error != nil {
		logger.Error("(postgres) failed to create extension: ", result.Error)
		log.Fatal("failed to create extension: " + result.Error.Error())
	}
	MakeMigrations(db)
	// DropVehiclePhotoColumn(db)
	// seedSystemAccount(db)
	return db
}
