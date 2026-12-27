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
	jraVenuesCachePrefixKey = "jraVenues:"
	// JraVenuesExpireTime expire time
	JraVenuesExpireTime = 5 * time.Minute
)

var _ JraVenuesCache = (*jraVenuesCache)(nil)

// JraVenuesCache cache interface
type JraVenuesCache interface {
	Set(ctx context.Context, id uint64, data *model.JraVenues, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraVenues, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraVenues, error)
	MultiSet(ctx context.Context, data []*model.JraVenues, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraVenuesCache define a cache struct
type jraVenuesCache struct {
	cache cache.Cache
}

// NewJraVenuesCache new a cache
func NewJraVenuesCache(cacheType *database.CacheType) JraVenuesCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraVenues{}
		})
		return &jraVenuesCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraVenues{}
		})
		return &jraVenuesCache{cache: c}
	}

	return nil // no cache
}

// GetJraVenuesCacheKey cache key
func (c *jraVenuesCache) GetJraVenuesCacheKey(id uint64) string {
	return jraVenuesCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraVenuesCache) Set(ctx context.Context, id uint64, data *model.JraVenues, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraVenuesCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraVenuesCache) Get(ctx context.Context, id uint64) (*model.JraVenues, error) {
	var data *model.JraVenues
	cacheKey := c.GetJraVenuesCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraVenuesCache) MultiSet(ctx context.Context, data []*model.JraVenues, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraVenuesCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraVenuesCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraVenues, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraVenuesCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraVenues)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraVenues)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraVenuesCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraVenuesCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraVenuesCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraVenuesCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraVenuesCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraVenuesCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
