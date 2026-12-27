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
	jraRaceBetTypesCachePrefixKey = "jraRaceBetTypes:"
	// JraRaceBetTypesExpireTime expire time
	JraRaceBetTypesExpireTime = 5 * time.Minute
)

var _ JraRaceBetTypesCache = (*jraRaceBetTypesCache)(nil)

// JraRaceBetTypesCache cache interface
type JraRaceBetTypesCache interface {
	Set(ctx context.Context, id uint64, data *model.JraRaceBetTypes, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraRaceBetTypes, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRaceBetTypes, error)
	MultiSet(ctx context.Context, data []*model.JraRaceBetTypes, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraRaceBetTypesCache define a cache struct
type jraRaceBetTypesCache struct {
	cache cache.Cache
}

// NewJraRaceBetTypesCache new a cache
func NewJraRaceBetTypesCache(cacheType *database.CacheType) JraRaceBetTypesCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRaceBetTypes{}
		})
		return &jraRaceBetTypesCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraRaceBetTypes{}
		})
		return &jraRaceBetTypesCache{cache: c}
	}

	return nil // no cache
}

// GetJraRaceBetTypesCacheKey cache key
func (c *jraRaceBetTypesCache) GetJraRaceBetTypesCacheKey(id uint64) string {
	return jraRaceBetTypesCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraRaceBetTypesCache) Set(ctx context.Context, id uint64, data *model.JraRaceBetTypes, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraRaceBetTypesCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraRaceBetTypesCache) Get(ctx context.Context, id uint64) (*model.JraRaceBetTypes, error) {
	var data *model.JraRaceBetTypes
	cacheKey := c.GetJraRaceBetTypesCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraRaceBetTypesCache) MultiSet(ctx context.Context, data []*model.JraRaceBetTypes, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraRaceBetTypesCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraRaceBetTypesCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraRaceBetTypes, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraRaceBetTypesCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraRaceBetTypes)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraRaceBetTypes)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraRaceBetTypesCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraRaceBetTypesCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRaceBetTypesCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraRaceBetTypesCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraRaceBetTypesCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraRaceBetTypesCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
