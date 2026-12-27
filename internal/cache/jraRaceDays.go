package cache

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-dev-frame/sponge/pkg/cache"
	"github.com/go-dev-frame/sponge/pkg/encoding"
	"github.com/go-dev-frame/sponge/pkg/utils"

	"jra/internal/database"
	"jra/internal/model"
)

const (
	// cache prefix key, must end with a colon
	jraRaceDaysCachePrefixKey = "jraRaceDays:"
	// JraRaceDaysExpireTime expire time
	JraRaceDaysExpireTime = 5 * time.Minute
)

var _ JraRaceDaysCache = (*jraRaceDaysCache)(nil)

// JraRaceDaysCache cache interface
type JraRaceDaysCache interface {
	Set(ctx context.Context, id uint64, data *model.JraRaceDays, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraRaceDays, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRaceDays, error)
	MultiSet(ctx context.Context, data []*model.JraRaceDays, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraRaceDaysCache define a cache struct
type jraRaceDaysCache struct {
	cache cache.Cache
}

// NewJraRaceDaysCache new a cache
func NewJraRaceDaysCache(cacheType *database.CacheType) JraRaceDaysCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRaceDays{}
		})
		return &jraRaceDaysCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRaceDays{}
		})
		return &jraRaceDaysCache{cache: c}
	}

	return nil // no cache
}

// GetJraRaceDaysCacheKey cache key
func (c *jraRaceDaysCache) GetJraRaceDaysCacheKey(id uint64) string {
	return jraRaceDaysCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraRaceDaysCache) Set(ctx context.Context, id uint64, data *model.JraRaceDays, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraRaceDaysCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraRaceDaysCache) Get(ctx context.Context, id uint64) (*model.JraRaceDays, error) {
	var data *model.JraRaceDays
	cacheKey := c.GetJraRaceDaysCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraRaceDaysCache) MultiSet(ctx context.Context, data []*model.JraRaceDays, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraRaceDaysCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraRaceDaysCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRaceDays, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraRaceDaysCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraRaceDays)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraRaceDays)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraRaceDaysCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraRaceDaysCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRaceDaysCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraRaceDaysCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRaceDaysCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraRaceDaysCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
