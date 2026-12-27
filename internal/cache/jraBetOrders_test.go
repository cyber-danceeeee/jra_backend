package cache

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/go-dev-frame/sponge/pkg/gotest"
	"github.com/go-dev-frame/sponge/pkg/utils"

	"jra/internal/database"
	"jra/internal/model"
)

func newJraBetOrdersCache() *gotest.Cache {
	record1 := &model.JraBetOrders{}
	record1.ID = 1
	record2 := &model.JraBetOrders{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraBetOrdersCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraBetOrdersCache_Set(t *testing.T) {
	c := newJraBetOrdersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetOrders)
	err := c.ICache.(JraBetOrdersCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraBetOrdersCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraBetOrdersCache_Get(t *testing.T) {
	c := newJraBetOrdersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetOrders)
	err := c.ICache.(JraBetOrdersCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraBetOrdersCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraBetOrdersCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraBetOrdersCache_MultiGet(t *testing.T) {
	c := newJraBetOrdersCache()
	defer c.Close()

	var testData []*model.JraBetOrders
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraBetOrders))
	}

	err := c.ICache.(JraBetOrdersCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraBetOrdersCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraBetOrders))
	}
}

func Test_jraBetOrdersCache_MultiSet(t *testing.T) {
	c := newJraBetOrdersCache()
	defer c.Close()

	var testData []*model.JraBetOrders
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraBetOrders))
	}

	err := c.ICache.(JraBetOrdersCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraBetOrdersCache_Del(t *testing.T) {
	c := newJraBetOrdersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetOrders)
	err := c.ICache.(JraBetOrdersCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraBetOrdersCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraBetOrdersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetOrders)
	err := c.ICache.(JraBetOrdersCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraBetOrdersCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraBetOrdersCache(t *testing.T) {
	c := NewJraBetOrdersCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraBetOrdersCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraBetOrdersCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
