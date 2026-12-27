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

func newJraRaceDaysCache() *gotest.Cache {
	record1 := &model.JraRaceDays{}
	record1.ID = 1
	record2 := &model.JraRaceDays{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraRaceDaysCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraRaceDaysCache_Set(t *testing.T) {
	c := newJraRaceDaysCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceDays)
	err := c.ICache.(JraRaceDaysCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraRaceDaysCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraRaceDaysCache_Get(t *testing.T) {
	c := newJraRaceDaysCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceDays)
	err := c.ICache.(JraRaceDaysCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraRaceDaysCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraRaceDaysCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraRaceDaysCache_MultiGet(t *testing.T) {
	c := newJraRaceDaysCache()
	defer c.Close()

	var testData []*model.JraRaceDays
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraRaceDays))
	}

	err := c.ICache.(JraRaceDaysCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraRaceDaysCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraRaceDays))
	}
}

func Test_jraRaceDaysCache_MultiSet(t *testing.T) {
	c := newJraRaceDaysCache()
	defer c.Close()

	var testData []*model.JraRaceDays
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraRaceDays))
	}

	err := c.ICache.(JraRaceDaysCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraRaceDaysCache_Del(t *testing.T) {
	c := newJraRaceDaysCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceDays)
	err := c.ICache.(JraRaceDaysCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraRaceDaysCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraRaceDaysCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceDays)
	err := c.ICache.(JraRaceDaysCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraRaceDaysCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraRaceDaysCache(t *testing.T) {
	c := NewJraRaceDaysCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraRaceDaysCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraRaceDaysCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
