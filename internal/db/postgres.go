package db

import (
	"fmt"
	"log"

	"os"

	"github.com/Elijah57/light-hub/internal/config"
	"github.com/Elijah57/light-hub/logger"
	gormLogger "gorm.io/gorm/logger"

	// "github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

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

	// logger.Info("connection to postgresDB successful")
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

	// db = db.Scopes(ActiveOnly)
	return db
}
