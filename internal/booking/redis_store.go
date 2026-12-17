// Session-based BookingStore implementation using Redis.

package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const defaultHoldTTL = 2 * time.Minute

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{rdb: rdb}
}

func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (rs *RedisStore) Book(b Booking) error {
	session, err := rs.hold(b)

	if err != nil {
		return err
	}

	log.Printf("Session booked on Redis: %v", session)

	return nil
}

func (rs *RedisStore) ListBookings(movieID string) []Booking {
	return []Booking{}
}

func (rs *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()
	ctx := context.Background()
	key := fmt.Sprintf("seat:%s:%s", b.MovieID, b.SeatID)

	b.ID = id
	val, err := json.Marshal(b)

	if err != nil {
		return Booking{}, err
	}

	res := rs.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX",
		TTL:  defaultHoldTTL,
	})

	ok := res.Val() == "OK"

	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	rs.rdb.Set(ctx, sessionKey(id), key, defaultHoldTTL) // for reverse lookup

	return Booking{
		ID:        id,
		MovieID:   b.MovieID,
		SeatID:    b.SeatID,
		UserID:    b.UserID,
		Status:    "held",
		ExpiresAt: now.Add(defaultHoldTTL),
	}, nil
}
