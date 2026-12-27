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
	jraRacesCachePrefixKey = "jraRaces:"
	// JraRacesExpireTime expire time
	JraRacesExpireTime = 5 * time.Minute
)

var _ JraRacesCache = (*jraRacesCache)(nil)

// JraRacesCache cache interface
type JraRacesCache interface {
	Set(ctx context.Context, id uint64, data *model.JraRaces, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraRaces, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRaces, error)
	MultiSet(ctx context.Context, data []*model.JraRaces, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraRacesCache define a cache struct
type jraRacesCache struct {
	cache cache.Cache
}

// NewJraRacesCache new a cache
func NewJraRacesCache(cacheType *database.CacheType) JraRacesCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRaces{}
		})
		return &jraRacesCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRaces{}
		})
		return &jraRacesCache{cache: c}
	}

	return nil // no cache
}

// GetJraRacesCacheKey cache key
func (c *jraRacesCache) GetJraRacesCacheKey(id uint64) string {
	return jraRacesCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraRacesCache) Set(ctx context.Context, id uint64, data *model.JraRaces, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraRacesCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraRacesCache) Get(ctx context.Context, id uint64) (*model.JraRaces, error) {
	var data *model.JraRaces
	cacheKey := c.GetJraRacesCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraRacesCache) MultiSet(ctx context.Context, data []*model.JraRaces, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraRacesCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraRacesCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRaces, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraRacesCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraRaces)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraRaces)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraRacesCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraRacesCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRacesCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraRacesCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRacesCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraRacesCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
