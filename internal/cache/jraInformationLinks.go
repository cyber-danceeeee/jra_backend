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
	jraInformationLinksCachePrefixKey = "jraInformationLinks:"
	// JraInformationLinksExpireTime expire time
	JraInformationLinksExpireTime = 5 * time.Minute
)

var _ JraInformationLinksCache = (*jraInformationLinksCache)(nil)

// JraInformationLinksCache cache interface
type JraInformationLinksCache interface {
	Set(ctx context.Context, id uint64, data *model.JraInformationLinks, duration time.Duration) error
	Get(ctx context.Context, id uint64) (*model.JraInformationLinks, error)
	MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraInformationLinks, error)
	MultiSet(ctx context.Context, data []*model.JraInformationLinks, duration time.Duration) error
	Del(ctx context.Context, id uint64) error
	SetPlaceholder(ctx context.Context, id uint64) error
	IsPlaceholderErr(err error) bool
}

// jraInformationLinksCache define a cache struct
type jraInformationLinksCache struct {
	cache cache.Cache
}

// NewJraInformationLinksCache new a cache
func NewJraInformationLinksCache(cacheType *database.CacheType) JraInformationLinksCache {
	jsonEncoding := encoding.JSONEncoding{}
	cachePrefix := ""

	cType := strings.ToLower(cacheType.CType)
	switch cType {
	case "redis":
		c := cache.NewRedisCache(cacheType.Rdb, cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraInformationLinks{}
		})
		return &jraInformationLinksCache{cache: c}
	case "memory":
		c := cache.NewMemoryCache(cachePrefix, jsonEncoding, func() interface{} {
			return &model.JraInformationLinks{}
		})
		return &jraInformationLinksCache{cache: c}
	}

	return nil // no cache
}

// GetJraInformationLinksCacheKey cache key
func (c *jraInformationLinksCache) GetJraInformationLinksCacheKey(id uint64) string {
	return jraInformationLinksCachePrefixKey + utils.Uint64ToStr(id)
}

// Set write to cache
func (c *jraInformationLinksCache) Set(ctx context.Context, id uint64, data *model.JraInformationLinks, duration time.Duration) error {
	if data == nil || id == 0 {
		return nil
	}
	cacheKey := c.GetJraInformationLinksCacheKey(id)
	err := c.cache.Set(ctx, cacheKey, data, duration)
	if err != nil {
		return err
	}
	return nil
}

// Get cache value
func (c *jraInformationLinksCache) Get(ctx context.Context, id uint64) (*model.JraInformationLinks, error) {
	var data *model.JraInformationLinks
	cacheKey := c.GetJraInformationLinksCacheKey(id)
	err := c.cache.Get(ctx, cacheKey, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// MultiSet multiple set cache
func (c *jraInformationLinksCache) MultiSet(ctx context.Context, data []*model.JraInformationLinks, duration time.Duration) error {
	valMap := make(map[string]interface{})
	for _, v := range data {
		cacheKey := c.GetJraInformationLinksCacheKey(v.ID)
		valMap[cacheKey] = v
	}

	err := c.cache.MultiSet(ctx, valMap, duration)
	if err != nil {
		return err
	}

	return nil
}

// MultiGet multiple get cache, return key in map is id value
func (c *jraInformationLinksCache) MultiGet(ctx context.Context, ids []uint64) (map[uint64]*model.JraInformationLinks, error) {
	var keys []string
	for _, v := range ids {
		cacheKey := c.GetJraInformationLinksCacheKey(v)
		keys = append(keys, cacheKey)
	}

	itemMap := make(map[string]*model.JraInformationLinks)
	err := c.cache.MultiGet(ctx, keys, itemMap)
	if err != nil {
		return nil, err
	}

	retMap := make(map[uint64]*model.JraInformationLinks)
	for _, id := range ids {
		val, ok := itemMap[c.GetJraInformationLinksCacheKey(id)]
		if ok {
			retMap[id] = val
		}
	}

	return retMap, nil
}

// Del delete cache
func (c *jraInformationLinksCache) Del(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraInformationLinksCacheKey(id)
	err := c.cache.Del(ctx, cacheKey)
	if err != nil {
		return err
	}
	return nil
}

// SetPlaceholder set placeholder value to cache
func (c *jraInformationLinksCache) SetPlaceholder(ctx context.Context, id uint64) error {
	cacheKey := c.GetJraInformationLinksCacheKey(id)
	return c.cache.SetCacheWithNotFound(ctx, cacheKey)
}

// IsPlaceholderErr check if cache is placeholder error
func (c *jraInformationLinksCache) IsPlaceholderErr(err error) bool {
	return errors.Is(err, cache.ErrPlaceholder)
}
