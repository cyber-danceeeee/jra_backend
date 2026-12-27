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
	jraBetOrdersCachePrefixKey = "jraBetOrders:"
	// JraBetOrdersExpireTime expire time
	JraBetOrdersExpireTime = 5 * time.Minute
)

var _ JraBetOrdersCache = (*jraBetOrdersCache)(nil)

// JraBetOrdersCache cache interface
type JraBetOrdersCache interface {
	Set(ctx context.Context, id uint64, data *model.JraBetOrders, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraBetOrders, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraBetOrders, error)
	MultiSet(ctx context.Context, data []*model.JraBetOrders, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraBetOrdersCache define a cache struct
type jraBetOrdersCache struct {
	cache cache.Cache
}

// NewJraBetOrdersCache new a cache
func NewJraBetOrdersCache(cacheType *database.CacheType) JraBetOrdersCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraBetOrders{}
		})
		return &jraBetOrdersCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraBetOrders{}
		})
		return &jraBetOrdersCache{cache: c}
	}

	return nil // no cache
}

// GetJraBetOrdersCacheKey cache key
func (c *jraBetOrdersCache) GetJraBetOrdersCacheKey(id uint64) string {
	return jraBetOrdersCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraBetOrdersCache) Set(ctx context.Context, id uint64, data *model.JraBetOrders, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraBetOrdersCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraBetOrdersCache) Get(ctx context.Context, id uint64) (*model.JraBetOrders, error) {
	var data *model.JraBetOrders
	cacheKey := c.GetJraBetOrdersCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraBetOrdersCache) MultiSet(ctx context.Context, data []*model.JraBetOrders, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraBetOrdersCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraBetOrdersCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraBetOrders, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraBetOrdersCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraBetOrders)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraBetOrders)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraBetOrdersCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraBetOrdersCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraBetOrdersCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraBetOrdersCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraBetOrdersCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraBetOrdersCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
