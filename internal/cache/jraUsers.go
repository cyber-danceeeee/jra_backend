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
	jraUsersCachePrefixKey = "jraUsers:"
	// JraUsersExpireTime expire time
	JraUsersExpireTime = 5 * time.Minute
)

var _ JraUsersCache = (*jraUsersCache)(nil)

// JraUsersCache cache interface
type JraUsersCache interface {
	Set(ctx context.Context, id uint64, data *model.JraUsers, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraUsers, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraUsers, error)
	MultiSet(ctx context.Context, data []*model.JraUsers, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraUsersCache define a cache struct
type jraUsersCache struct {
	cache cache.Cache
}

// NewJraUsersCache new a cache
func NewJraUsersCache(cacheType *database.CacheType) JraUsersCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraUsers{}
		})
		return &jraUsersCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraUsers{}
		})
		return &jraUsersCache{cache: c}
	}

	return nil // no cache
}

// GetJraUsersCacheKey cache key
func (c *jraUsersCache) GetJraUsersCacheKey(id uint64) string {
	return jraUsersCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraUsersCache) Set(ctx context.Context, id uint64, data *model.JraUsers, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraUsersCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraUsersCache) Get(ctx context.Context, id uint64) (*model.JraUsers, error) {
	var data *model.JraUsers
	cacheKey := c.GetJraUsersCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraUsersCache) MultiSet(ctx context.Context, data []*model.JraUsers, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraUsersCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraUsersCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraUsers, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraUsersCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraUsers)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraUsers)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraUsersCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraUsersCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraUsersCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraUsersCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraUsersCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraUsersCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
