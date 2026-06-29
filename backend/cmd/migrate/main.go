package main

import (
	"log"
	"os"

	"portfolio/internal/database"
	"portfolio/internal/models"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(
		&models.Asset{},
		&models.TickerHistory{},
		&models.Event{},
		&models.PurchaseDetail{},
		&models.SaleDetail{},
		&models.SplitDetail{},
		&models.BonusDetail{},
		&models.TickerChangeDetail{},
		&models.EarningDetail{},
		&models.Position{},
		&models.MonthlyResult{},
	); err != nil {
		log.Fatal(err)
	}

	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_monthly_results_consolidated_month
		ON monthly_results (month) WHERE asset_id IS NULL`).Error; err != nil {
		log.Fatal(err)
	}

	if err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_monthly_results_asset_month_not_null
		ON monthly_results (asset_id, month) WHERE asset_id IS NOT NULL`).Error; err != nil {
		log.Fatal(err)
	}
}
