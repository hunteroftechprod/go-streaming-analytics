package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"go-streaming-analytics/internal/analytics"
	"time"
)

var ErrMissing = errors.New("device not found")
var ErrConflict = errors.New("concurrent update retry budget exceeded")

type Store struct{ Client *redis.Client }

func New(addr, password string) *Store {
	return &Store{redis.NewClient(&redis.Options{Addr: addr, Password: password, PoolSize: 64})}
}
func key(id string) string    { return "stream:{" + id + "}:state" }
func cached(id string) string { return "stream:{" + id + "}:latest" }

// Atomic compare-and-swap; all statistical calculations happen in Go.
var commit = redis.NewScript(`
local old=redis.call('GET',KEYS[1]) or ''
if old~=ARGV[1] then return 0 end
redis.call('SET',KEYS[1],ARGV[2],'EX',3600)
redis.call('SET',KEYS[2],ARGV[3],'EX',3600)
return 1`)

func (s *Store) Update(ctx context.Context, m analytics.Metric) (analytics.Result, error) {
	for attempt := 0; attempt < 24; attempt++ {
		raw, err := s.Client.Get(ctx, key(m.DeviceID)).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			return analytics.Result{}, err
		}
		var state analytics.State
		if raw != "" {
			if err = json.Unmarshal([]byte(raw), &state); err != nil {
				return analytics.Result{}, err
			}
		}
		next := analytics.Apply(state, m)
		body, err := json.Marshal(next)
		if err != nil {
			return analytics.Result{}, err
		}
		result, err := json.Marshal(next.Latest)
		if err != nil {
			return analytics.Result{}, err
		}
		ok, err := commit.Run(ctx, s.Client, []string{key(m.DeviceID), cached(m.DeviceID)}, raw, string(body), string(result)).Int()
		if err != nil {
			return analytics.Result{}, err
		}
		if ok == 1 {
			return next.Latest, nil
		}
		select {
		case <-ctx.Done():
			return analytics.Result{}, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 100 * time.Microsecond):
		}
	}
	return analytics.Result{}, ErrConflict
}
func (s *Store) Read(ctx context.Context, id string, useCache bool) (analytics.Result, error) {
	k := key(id)
	if useCache {
		k = cached(id)
	}
	raw, err := s.Client.Get(ctx, k).Bytes()
	if errors.Is(err, redis.Nil) {
		return analytics.Result{}, ErrMissing
	}
	if err != nil {
		return analytics.Result{}, err
	}
	var r analytics.Result
	if useCache {
		err = json.Unmarshal(raw, &r)
	} else {
		var state analytics.State
		err = json.Unmarshal(raw, &state)
		if err == nil {
			r = analytics.Recompute(state)
		}
	}
	if err != nil {
		return r, fmt.Errorf("decode state: %w", err)
	}
	return r, nil
}
