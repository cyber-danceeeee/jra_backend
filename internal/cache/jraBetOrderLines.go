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
	jraBetOrderLinesCachePrefixKey = "jraBetOrderLines:"
	// JraBetOrderLinesExpireTime expire time
	JraBetOrderLinesExpireTime = 5 * time.Minute
)

var _ JraBetOrderLinesCache = (*jraBetOrderLinesCache)(nil)

// JraBetOrderLinesCache cache interface
type JraBetOrderLinesCache interface {
	Set(ctx context.Context, id uint64, data *model.JraBetOrderLines, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraBetOrderLines, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraBetOrderLines, error)
	MultiSet(ctx context.Context, data []*model.JraBetOrderLines, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraBetOrderLinesCache define a cache struct
type jraBetOrderLinesCache struct {
	cache cache.Cache
}

// NewJraBetOrderLinesCache new a cache
func NewJraBetOrderLinesCache(cacheType *database.CacheType) JraBetOrderLinesCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraBetOrderLines{}
		})
		return &jraBetOrderLinesCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraBetOrderLines{}
		})
		return &jraBetOrderLinesCache{cache: c}
	}

	return nil // no cache
}

// GetJraBetOrderLinesCacheKey cache key
func (c *jraBetOrderLinesCache) GetJraBetOrderLinesCacheKey(id uint64) string {
	return jraBetOrderLinesCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraBetOrderLinesCache) Set(ctx context.Context, id uint64, data *model.JraBetOrderLines, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraBetOrderLinesCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraBetOrderLinesCache) Get(ctx context.Context, id uint64) (*model.JraBetOrderLines, error) {
	var data *model.JraBetOrderLines
	cacheKey := c.GetJraBetOrderLinesCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraBetOrderLinesCache) MultiSet(ctx context.Context, data []*model.JraBetOrderLines, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraBetOrderLinesCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraBetOrderLinesCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraBetOrderLines, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraBetOrderLinesCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraBetOrderLines)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraBetOrderLines)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraBetOrderLinesCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraBetOrderLinesCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraBetOrderLinesCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraBetOrderLinesCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraBetOrderLinesCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraBetOrderLinesCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
