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

func newJraRaceBetTypesCache() *gotest.Cache {
	record1 := &model.JraRaceBetTypes{}
	record1.ID = 1
	record2 := &model.JraRaceBetTypes{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraRaceBetTypesCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraRaceBetTypesCache_Set(t *testing.T) {
	c := newJraRaceBetTypesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceBetTypes)
	err := c.ICache.(JraRaceBetTypesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraRaceBetTypesCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraRaceBetTypesCache_Get(t *testing.T) {
	c := newJraRaceBetTypesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceBetTypes)
	err := c.ICache.(JraRaceBetTypesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraRaceBetTypesCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraRaceBetTypesCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraRaceBetTypesCache_MultiGet(t *testing.T) {
	c := newJraRaceBetTypesCache()
	defer c.Close()

	var testData []*model.JraRaceBetTypes
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraRaceBetTypes))
	}

	err := c.ICache.(JraRaceBetTypesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraRaceBetTypesCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraRaceBetTypes))
	}
}

func Test_jraRaceBetTypesCache_MultiSet(t *testing.T) {
	c := newJraRaceBetTypesCache()
	defer c.Close()

	var testData []*model.JraRaceBetTypes
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraRaceBetTypes))
	}

	err := c.ICache.(JraRaceBetTypesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraRaceBetTypesCache_Del(t *testing.T) {
	c := newJraRaceBetTypesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceBetTypes)
	err := c.ICache.(JraRaceBetTypesCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraRaceBetTypesCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraRaceBetTypesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaceBetTypes)
	err := c.ICache.(JraRaceBetTypesCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraRaceBetTypesCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraRaceBetTypesCache(t *testing.T) {
	c := NewJraRaceBetTypesCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraRaceBetTypesCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraRaceBetTypesCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
