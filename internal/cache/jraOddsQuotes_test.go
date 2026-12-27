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

func newJraOddsQuotesCache() *gotest.Cache {
	record1 := &model.JraOddsQuotes{}
	record1.ID = 1
	record2 := &model.JraOddsQuotes{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraOddsQuotesCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraOddsQuotesCache_Set(t *testing.T) {
	c := newJraOddsQuotesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraOddsQuotes)
	err := c.ICache.(JraOddsQuotesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraOddsQuotesCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraOddsQuotesCache_Get(t *testing.T) {
	c := newJraOddsQuotesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraOddsQuotes)
	err := c.ICache.(JraOddsQuotesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraOddsQuotesCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraOddsQuotesCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraOddsQuotesCache_MultiGet(t *testing.T) {
	c := newJraOddsQuotesCache()
	defer c.Close()

	var testData []*model.JraOddsQuotes
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraOddsQuotes))
	}

	err := c.ICache.(JraOddsQuotesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraOddsQuotesCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraOddsQuotes))
	}
}

func Test_jraOddsQuotesCache_MultiSet(t *testing.T) {
	c := newJraOddsQuotesCache()
	defer c.Close()

	var testData []*model.JraOddsQuotes
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraOddsQuotes))
	}

	err := c.ICache.(JraOddsQuotesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraOddsQuotesCache_Del(t *testing.T) {
	c := newJraOddsQuotesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraOddsQuotes)
	err := c.ICache.(JraOddsQuotesCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraOddsQuotesCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraOddsQuotesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraOddsQuotes)
	err := c.ICache.(JraOddsQuotesCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraOddsQuotesCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraOddsQuotesCache(t *testing.T) {
	c := NewJraOddsQuotesCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraOddsQuotesCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraOddsQuotesCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
