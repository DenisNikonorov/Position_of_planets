package main

import (
	"planets/internal/app/ds"
	"planets/internal/app/dsn"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	db, err := gorm.Open(postgres.Open(dsn.FromEnv()), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	if err := db.AutoMigrate(
		&ds.Planet{},
		&ds.User{},
		&ds.Like{},
	); err != nil {
		panic("cant migrate db")
	}

	// Индекс под фильтр списка планет: status = 'published' AND distance_from_sun <= maxDist.
	// Для демонстрации ускорения его можно удалить (db/indexes_down.sql) и создать заново
	// (db/indexes_up.sql или повторный запуск миграции).
	if err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_planets_status_distance ON planets (status, distance_from_sun)`).Error; err != nil {
		panic("cant create planets index")
	}
}
