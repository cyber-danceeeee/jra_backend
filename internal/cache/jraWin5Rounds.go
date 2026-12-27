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
	jraWin5RoundsCachePrefixKey = "jraWin5Rounds:"
	// JraWin5RoundsExpireTime expire time
	JraWin5RoundsExpireTime = 5 * time.Minute
)

var _ JraWin5RoundsCache = (*jraWin5RoundsCache)(nil)

// JraWin5RoundsCache cache interface
type JraWin5RoundsCache interface {
	Set(ctx context.Context, id uint64, data *model.JraWin5Rounds, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraWin5Rounds, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraWin5Rounds, error)
	MultiSet(ctx context.Context, data []*model.JraWin5Rounds, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraWin5RoundsCache define a cache struct
type jraWin5RoundsCache struct {
	cache cache.Cache
}

// NewJraWin5RoundsCache new a cache
func NewJraWin5RoundsCache(cacheType *database.CacheType) JraWin5RoundsCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraWin5Rounds{}
		})
		return &jraWin5RoundsCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraWin5Rounds{}
		})
		return &jraWin5RoundsCache{cache: c}
	}

	return nil // no cache
}

// GetJraWin5RoundsCacheKey cache key
func (c *jraWin5RoundsCache) GetJraWin5RoundsCacheKey(id uint64) string {
	return jraWin5RoundsCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraWin5RoundsCache) Set(ctx context.Context, id uint64, data *model.JraWin5Rounds, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraWin5RoundsCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraWin5RoundsCache) Get(ctx context.Context, id uint64) (*model.JraWin5Rounds, error) {
	var data *model.JraWin5Rounds
	cacheKey := c.GetJraWin5RoundsCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraWin5RoundsCache) MultiSet(ctx context.Context, data []*model.JraWin5Rounds, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraWin5RoundsCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraWin5RoundsCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraWin5Rounds, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraWin5RoundsCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraWin5Rounds)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraWin5Rounds)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraWin5RoundsCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraWin5RoundsCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraWin5RoundsCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraWin5RoundsCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraWin5RoundsCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraWin5RoundsCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
