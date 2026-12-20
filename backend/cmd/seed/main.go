package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"time"

	"planets/internal/app/ds"
	"planets/internal/app/dsn"
	"planets/internal/app/repository"

	"github.com/go-faker/faker/v4"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	count := flag.Int("n", 100000, "сколько планет сгенерировать")
	batchSize := flag.Int("batch", 1000, "размер батча вставки")
	flag.Parse()

	_ = godotenv.Load()

	db, err := gorm.Open(postgres.Open(dsn.FromEnv()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("не удалось подключиться к БД: %v", err)
	}

	userIDs, err := loadUserIDs(db)
	if err != nil {
		log.Fatalf("не удалось получить пользователей: %v", err)
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Now().UTC()

	created := 0
	for created < *count {
		size := *batchSize
		if remaining := *count - created; remaining < size {
			size = remaining
		}

		batch := make([]ds.Planet, 0, size)
		for i := 0; i < size; i++ {
			index := created + i + 1
			createdAt := randomTime(rng, start, end)
			batch = append(batch, ds.Planet{
				UserID:          userIDs[rng.Intn(len(userIDs))],
				ImageURL:        "",
				URLVideo:        "",
				Name:            truncate(fmt.Sprintf("%s-%d", faker.Word(), index), 50),
				Description:     truncate(faker.Sentence(), 255),
				DistanceFromSun: round3(rng.Float64() * 12),
				Perihelion:      round3(rng.Float64() * 500),
				ObservationDate: randomDate(rng, start, end),
				Status:          randomStatus(rng),
				CreatedAt:       createdAt,
				UpdatedAt:       createdAt,
			})
		}

		if err := db.Session(&gorm.Session{SkipHooks: true}).CreateInBatches(&batch, *batchSize).Error; err != nil {
			log.Fatalf("не удалось вставить батч: %v", err)
		}
		created += size
		if created%10000 == 0 || created == *count {
			log.Printf("сгенерировано %d/%d планет", created, *count)
		}
	}

	if err := db.Exec("ANALYZE planets").Error; err != nil {
		log.Printf("ANALYZE planets не выполнен: %v", err)
	}
	log.Printf("готово: добавлено %d планет", created)
}

func loadUserIDs(db *gorm.DB) ([]uint, error) {
	var ids []uint
	if err := db.Model(&ds.User{}).Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		return ids, nil
	}

	hashed, err := repository.HashPassword("seedpassword")
	if err != nil {
		return nil, err
	}
	user := ds.User{Login: "seeduser", Password: hashed}
	if err := db.Create(&user).Error; err != nil {
		return nil, err
	}
	return []uint{user.ID}, nil
}

func randomStatus(rng *rand.Rand) string {
	roll := rng.Intn(100)
	switch {
	case roll < 95:
		return ds.PlanetStatusPublished
	case roll < 98:
		return ds.PlanetStatusDraft
	default:
		return ds.PlanetStatusDeleted
	}
}

func randomTime(rng *rand.Rand, start, end time.Time) time.Time {
	if !end.After(start) {
		return start
	}
	delta := end.Unix() - start.Unix()
	return time.Unix(start.Unix()+rng.Int63n(delta), 0).UTC()
}

func randomDate(rng *rand.Rand, start, end time.Time) string {
	return randomTime(rng, start, end).Format("2006-01-02")
}

func round3(value float64) float64 {
	return math.Round(value*1000) / 1000
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}
