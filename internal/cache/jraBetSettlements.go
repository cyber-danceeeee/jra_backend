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
	jraBetSettlementsCachePrefixKey = "jraBetSettlements:"
	// JraBetSettlementsExpireTime expire time
	JraBetSettlementsExpireTime = 5 * time.Minute
)

var _ JraBetSettlementsCache = (*jraBetSettlementsCache)(nil)

// JraBetSettlementsCache cache interface
type JraBetSettlementsCache interface {
	Set(ctx context.Context, id uint64, data *model.JraBetSettlements, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraBetSettlements, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraBetSettlements, error)
	MultiSet(ctx context.Context, data []*model.JraBetSettlements, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraBetSettlementsCache define a cache struct
type jraBetSettlementsCache struct {
	cache cache.Cache
}

// NewJraBetSettlementsCache new a cache
func NewJraBetSettlementsCache(cacheType *database.CacheType) JraBetSettlementsCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraBetSettlements{}
		})
		return &jraBetSettlementsCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraBetSettlements{}
		})
		return &jraBetSettlementsCache{cache: c}
	}

	return nil // no cache
}

// GetJraBetSettlementsCacheKey cache key
func (c *jraBetSettlementsCache) GetJraBetSettlementsCacheKey(id uint64) string {
	return jraBetSettlementsCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraBetSettlementsCache) Set(ctx context.Context, id uint64, data *model.JraBetSettlements, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraBetSettlementsCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraBetSettlementsCache) Get(ctx context.Context, id uint64) (*model.JraBetSettlements, error) {
	var data *model.JraBetSettlements
	cacheKey := c.GetJraBetSettlementsCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraBetSettlementsCache) MultiSet(ctx context.Context, data []*model.JraBetSettlements, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraBetSettlementsCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraBetSettlementsCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraBetSettlements, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraBetSettlementsCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraBetSettlements)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraBetSettlements)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraBetSettlementsCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraBetSettlementsCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraBetSettlementsCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraBetSettlementsCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraBetSettlementsCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraBetSettlementsCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
