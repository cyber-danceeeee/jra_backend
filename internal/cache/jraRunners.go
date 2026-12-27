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
	jraRunnersCachePrefixKey = "jraRunners:"
	// JraRunnersExpireTime expire time
	JraRunnersExpireTime = 5 * time.Minute
)

var _ JraRunnersCache = (*jraRunnersCache)(nil)

// JraRunnersCache cache interface
type JraRunnersCache interface {
	Set(ctx context.Context, id uint64, data *model.JraRunners, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraRunners, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRunners, error)
	MultiSet(ctx context.Context, data []*model.JraRunners, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraRunnersCache define a cache struct
type jraRunnersCache struct {
	cache cache.Cache
}

// NewJraRunnersCache new a cache
func NewJraRunnersCache(cacheType *database.CacheType) JraRunnersCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRunners{}
		})
		return &jraRunnersCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRunners{}
		})
		return &jraRunnersCache{cache: c}
	}

	return nil // no cache
}

// GetJraRunnersCacheKey cache key
func (c *jraRunnersCache) GetJraRunnersCacheKey(id uint64) string {
	return jraRunnersCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraRunnersCache) Set(ctx context.Context, id uint64, data *model.JraRunners, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraRunnersCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraRunnersCache) Get(ctx context.Context, id uint64) (*model.JraRunners, error) {
	var data *model.JraRunners
	cacheKey := c.GetJraRunnersCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraRunnersCache) MultiSet(ctx context.Context, data []*model.JraRunners, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraRunnersCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraRunnersCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRunners, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraRunnersCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraRunners)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraRunners)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraRunnersCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraRunnersCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRunnersCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraRunnersCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRunnersCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraRunnersCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
