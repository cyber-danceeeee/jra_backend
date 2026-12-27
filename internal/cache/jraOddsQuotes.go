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
	jraOddsQuotesCachePrefixKey = "jraOddsQuotes:"
	// JraOddsQuotesExpireTime expire time
	JraOddsQuotesExpireTime = 5 * time.Minute
)

var _ JraOddsQuotesCache = (*jraOddsQuotesCache)(nil)

// JraOddsQuotesCache cache interface
type JraOddsQuotesCache interface {
	Set(ctx context.Context, id uint64, data *model.JraOddsQuotes, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraOddsQuotes, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraOddsQuotes, error)
	MultiSet(ctx context.Context, data []*model.JraOddsQuotes, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraOddsQuotesCache define a cache struct
type jraOddsQuotesCache struct {
	cache cache.Cache
}

// NewJraOddsQuotesCache new a cache
func NewJraOddsQuotesCache(cacheType *database.CacheType) JraOddsQuotesCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraOddsQuotes{}
		})
		return &jraOddsQuotesCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraOddsQuotes{}
		})
		return &jraOddsQuotesCache{cache: c}
	}

	return nil // no cache
}

// GetJraOddsQuotesCacheKey cache key
func (c *jraOddsQuotesCache) GetJraOddsQuotesCacheKey(id uint64) string {
	return jraOddsQuotesCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraOddsQuotesCache) Set(ctx context.Context, id uint64, data *model.JraOddsQuotes, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraOddsQuotesCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraOddsQuotesCache) Get(ctx context.Context, id uint64) (*model.JraOddsQuotes, error) {
	var data *model.JraOddsQuotes
	cacheKey := c.GetJraOddsQuotesCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraOddsQuotesCache) MultiSet(ctx context.Context, data []*model.JraOddsQuotes, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraOddsQuotesCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraOddsQuotesCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraOddsQuotes, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraOddsQuotesCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraOddsQuotes)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraOddsQuotes)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraOddsQuotesCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraOddsQuotesCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraOddsQuotesCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraOddsQuotesCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraOddsQuotesCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraOddsQuotesCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
