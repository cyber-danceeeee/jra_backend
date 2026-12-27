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
	jraWin5LegsCachePrefixKey = "jraWin5Legs:"
	// JraWin5LegsExpireTime expire time
	JraWin5LegsExpireTime = 5 * time.Minute
)

var _ JraWin5LegsCache = (*jraWin5LegsCache)(nil)

// JraWin5LegsCache cache interface
type JraWin5LegsCache interface {
	Set(ctx context.Context, id uint64, data *model.JraWin5Legs, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraWin5Legs, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraWin5Legs, error)
	MultiSet(ctx context.Context, data []*model.JraWin5Legs, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraWin5LegsCache define a cache struct
type jraWin5LegsCache struct {
	cache cache.Cache
}

// NewJraWin5LegsCache new a cache
func NewJraWin5LegsCache(cacheType *database.CacheType) JraWin5LegsCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraWin5Legs{}
		})
		return &jraWin5LegsCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraWin5Legs{}
		})
		return &jraWin5LegsCache{cache: c}
	}

	return nil // no cache
}

// GetJraWin5LegsCacheKey cache key
func (c *jraWin5LegsCache) GetJraWin5LegsCacheKey(id uint64) string {
	return jraWin5LegsCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraWin5LegsCache) Set(ctx context.Context, id uint64, data *model.JraWin5Legs, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraWin5LegsCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraWin5LegsCache) Get(ctx context.Context, id uint64) (*model.JraWin5Legs, error) {
	var data *model.JraWin5Legs
	cacheKey := c.GetJraWin5LegsCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraWin5LegsCache) MultiSet(ctx context.Context, data []*model.JraWin5Legs, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraWin5LegsCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraWin5LegsCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraWin5Legs, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraWin5LegsCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraWin5Legs)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraWin5Legs)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraWin5LegsCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraWin5LegsCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraWin5LegsCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraWin5LegsCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraWin5LegsCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraWin5LegsCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
