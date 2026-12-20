package ds

import "time"

// Статусы планеты. Хранятся только в БД и никогда не отдаются клиенте:
// в интерфейсе это разные окна (черновик / публикация / удалено).
const (
	PlanetStatusDraft     = "draft"
	PlanetStatusPublished = "published"
	PlanetStatusDeleted   = "deleted"
)

// Planet — модель планеты, отображается в таблицу planets.
//
// Системные поля (ID, UserID, Status, CreatedAt, UpdatedAt) вычисляются
// на бэкенде и никогда не приходят от клиента.
type Planet struct {
	ID              uint    `gorm:"primaryKey"`
	UserID          uint    `gorm:"not null"`
	ImageURL        string  `gorm:"type:varchar(150)"`
	URLVideo        string  `gorm:"type:varchar(150)"`
	Name            string  `gorm:"type:varchar(50);not null"`
	Description     string  `gorm:"type:varchar(255)"`
	DistanceFromSun float64 `gorm:"not null;default:0"`
	Perihelion      float64 `gorm:"not null;default:0"`
	ObservationDate string  `gorm:"type:varchar(10)"`
	Status          string  `gorm:"type:varchar(20);not null;default:'draft'"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type User struct {
	ID          uint   `gorm:"primaryKey"`
	Login       string `gorm:"type:varchar(25);unique;not null"`
	Password    string `gorm:"type:varchar(100);not null"`
	IsModerator bool   `gorm:"type:boolean;default:false"`
}

type Like struct {
	ID       uint `gorm:"primaryKey"`
	UserID   uint `gorm:"not null;uniqueIndex:idx_user_planet"`
	PlanetID uint `gorm:"not null;uniqueIndex:idx_user_planet"`
}

// PlanetSerializer — единый набор полей для любого ответа с планетой.
// Набор полей не зависит от наличия данных: пустое значение остаётся
// пустой строкой или нулём, но не исчезает и не становится null.
type PlanetSerializer struct {
	ID              uint   `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	ImageURL        string `json:"image_url"`
	URLVideo        string `json:"url_video"`
	DistanceFromSun string `json:"distance_from_sun"`
	Perihelion      string `json:"perihelion"`
	ObservationDate string `json:"observation_date"`
	LikesCount      int    `json:"likes_count"`
	Liked           int    `json:"liked"`
	IsOwner         int    `json:"is_owner"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type UserSerializer struct {
	ID    uint   `json:"id"`
	Login string `json:"login"`
}

// PlanetsPage — страница списка планет для GET /api/planets.
// total нужен фронтенду, чтобы посчитать число страниц.
type PlanetsPage struct {
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
	Data  []PlanetSerializer `json:"data"`
}

// FeedResponse — ответ GET /api/planets/feed.
// position — порядковый номер карточки в текущем наборе (1..total),
// cycle — номер круга: после просмотра total карточек набор пересоздаётся.
type FeedResponse struct {
	Session  string           `json:"session"`
	Position int              `json:"position"`
	Total    int              `json:"total"`
	Cycle    int              `json:"cycle"`
	Planet   PlanetSerializer `json:"planet"`
}

// CreatePlanetRequest — тело POST /api/planets (этап 1).
// multipart-форма: обязательное имя плюс файлы под ключами
// image_url и url_video. Остальные поля заполняются вторым этапом, в PUT,
// поэтому здесь они отсутствуют и остаются пустыми.
type CreatePlanetRequest struct {
	Name string `form:"name" binding:"required"`
}

// PublishPlanetRequest — тело PUT /api/planets/:id (этап 2).
// Только бизнес-поля, без id/status/timestamps: их считает бэкенд.
// Числа — указатели, иначе обязательный тег отбросил бы нулевое значение,
// а 0 — валидное расстояние.
type PublishPlanetRequest struct {
	Description     string   `json:"description" binding:"required"`
	DistanceFromSun *float64 `json:"distance_from_sun" binding:"required"`
	Perihelion      *float64 `json:"perihelion" binding:"required"`
	ObservationDate string   `json:"observation_date" binding:"required"`
}

// LikeRequest — тело POST /api/planets/:id/like. 1 ставит лайк, 0 отменяет.
// Указатель обязателен: тег required отбрасывает нулевое значение,
// а 0 — это валидное «отменить лайк».
type LikeRequest struct {
	Like *int `json:"like" binding:"required,oneof=0 1"`
}

// RegisterUserRequest — тело POST /api/users.
// id и is_moderator — системные поля, клиент их не передаёт.
type RegisterUserRequest struct {
	Login    string `json:"login" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=4"`
}
