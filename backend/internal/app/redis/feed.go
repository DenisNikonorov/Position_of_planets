package redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// ErrFeedNotFound — лента для сессии/пользователя ещё не сформирована
// или истекла по TTL.
var ErrFeedNotFound = errors.New("feed not found")

const (
	feedPrefix     = "feed."
	feedMetaSuffix = ".meta"
	feedTTL        = 24 * time.Hour
)

// FeedMeta — служебные поля ленты: текущая позиция (1..total),
// номер круга и время формирования набора.
type FeedMeta struct {
	Position  int
	Cycle     int
	CreatedAt string
}

// GuestFeedScope — область ленты гостя по идентификатору сессии.
func GuestFeedScope(session string) string {
	return "guest." + session
}

// UserFeedScope — область ленты авторизованного пользователя.
func UserFeedScope(userID uint) string {
	return "user." + strconv.FormatUint(uint64(userID), 10)
}

func feedCardsKey(scope string) string {
	return servicePrefix + feedPrefix + scope
}

func feedMetaKey(scope string) string {
	return feedCardsKey(scope) + feedMetaSuffix
}

// SaveFeed сохраняет новый набор карточек: ZSET, где member — id планеты,
// а score — порядковый номер 1..N. Старые ключи области заменяются,
// метаданные сбрасываются на позицию 1 и переданный номер круга.
func (c *Client) SaveFeed(ctx context.Context, scope string, ids []uint, cycle int) error {
	cardsKey := feedCardsKey(scope)
	metaKey := feedMetaKey(scope)

	pipe := c.client.TxPipeline()
	pipe.Del(ctx, cardsKey, metaKey)

	if len(ids) > 0 {
		members := make([]goredis.Z, 0, len(ids))
		for i, id := range ids {
			members = append(members, goredis.Z{
				Score:  float64(i + 1),
				Member: strconv.FormatUint(uint64(id), 10),
			})
		}
		pipe.ZAdd(ctx, cardsKey, members...)
	}

	pipe.HSet(ctx, metaKey, map[string]interface{}{
		"position":   1,
		"cycle":      cycle,
		"created_at": time.Now().UTC().Format(time.RFC3339),
	})
	pipe.Expire(ctx, cardsKey, feedTTL)
	pipe.Expire(ctx, metaKey, feedTTL)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("сохранение ленты в redis: %w", err)
	}
	return nil
}

// FeedCards возвращает все карточки ленты в порядке порядковых номеров.
func (c *Client) FeedCards(ctx context.Context, scope string) ([]uint, error) {
	raw, err := c.client.ZRange(ctx, feedCardsKey(scope), 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("чтение карточек ленты: %w", err)
	}

	ids := make([]uint, 0, len(raw))
	for _, item := range raw {
		id, err := strconv.ParseUint(item, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("разбор id карточки ленты: %w", err)
		}
		ids = append(ids, uint(id))
	}
	return ids, nil
}

// GetFeedMeta читает позицию и номер круга ленты.
func (c *Client) GetFeedMeta(ctx context.Context, scope string) (FeedMeta, error) {
	values, err := c.client.HGetAll(ctx, feedMetaKey(scope)).Result()
	if err != nil {
		return FeedMeta{}, fmt.Errorf("чтение метаданных ленты: %w", err)
	}
	if len(values) == 0 {
		return FeedMeta{}, ErrFeedNotFound
	}

	meta := FeedMeta{CreatedAt: values["created_at"]}
	if meta.Position, err = strconv.Atoi(values["position"]); err != nil {
		meta.Position = 1
	}
	if meta.Cycle, err = strconv.Atoi(values["cycle"]); err != nil {
		meta.Cycle = 1
	}
	return meta, nil
}

// FeedCardID возвращает id карточки на позиции 1..N.
func (c *Client) FeedCardID(ctx context.Context, scope string, position int) (uint, error) {
	if position < 1 {
		return 0, ErrFeedNotFound
	}

	raw, err := c.client.ZRange(ctx, feedCardsKey(scope), int64(position-1), int64(position-1)).Result()
	if err != nil {
		return 0, fmt.Errorf("чтение карточки ленты: %w", err)
	}
	if len(raw) == 0 {
		return 0, ErrFeedNotFound
	}

	id, err := strconv.ParseUint(raw[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("разбор id карточки ленты: %w", err)
	}
	return uint(id), nil
}

// SetFeedPosition запоминает текущую позицию ленты и продлевает TTL.
func (c *Client) SetFeedPosition(ctx context.Context, scope string, position int) error {
	pipe := c.client.TxPipeline()
	pipe.HSet(ctx, feedMetaKey(scope), "position", position)
	pipe.Expire(ctx, feedCardsKey(scope), feedTTL)
	pipe.Expire(ctx, feedMetaKey(scope), feedTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("обновление позиции ленты: %w", err)
	}
	return nil
}

// GetFeedCycle возвращает текущий номер круга (0, если ленты нет).
func (c *Client) GetFeedCycle(ctx context.Context, scope string) (int, error) {
	meta, err := c.GetFeedMeta(ctx, scope)
	if errors.Is(err, ErrFeedNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return meta.Cycle, nil
}
