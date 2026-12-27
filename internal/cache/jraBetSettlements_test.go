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

func newJraBetSettlementsCache() *gotest.Cache {
	record1 := &model.JraBetSettlements{}
	record1.ID = 1
	record2 := &model.JraBetSettlements{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraBetSettlementsCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraBetSettlementsCache_Set(t *testing.T) {
	c := newJraBetSettlementsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetSettlements)
	err := c.ICache.(JraBetSettlementsCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraBetSettlementsCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraBetSettlementsCache_Get(t *testing.T) {
	c := newJraBetSettlementsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetSettlements)
	err := c.ICache.(JraBetSettlementsCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraBetSettlementsCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraBetSettlementsCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraBetSettlementsCache_MultiGet(t *testing.T) {
	c := newJraBetSettlementsCache()
	defer c.Close()

	var testData []*model.JraBetSettlements
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraBetSettlements))
	}

	err := c.ICache.(JraBetSettlementsCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraBetSettlementsCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraBetSettlements))
	}
}

func Test_jraBetSettlementsCache_MultiSet(t *testing.T) {
	c := newJraBetSettlementsCache()
	defer c.Close()

	var testData []*model.JraBetSettlements
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraBetSettlements))
	}

	err := c.ICache.(JraBetSettlementsCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraBetSettlementsCache_Del(t *testing.T) {
	c := newJraBetSettlementsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetSettlements)
	err := c.ICache.(JraBetSettlementsCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraBetSettlementsCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraBetSettlementsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraBetSettlements)
	err := c.ICache.(JraBetSettlementsCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraBetSettlementsCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraBetSettlementsCache(t *testing.T) {
	c := NewJraBetSettlementsCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraBetSettlementsCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraBetSettlementsCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
