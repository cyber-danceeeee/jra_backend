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

func newJraVenuesCache() *gotest.Cache {
	record1 := &model.JraVenues{}
	record1.ID = 1
	record2 := &model.JraVenues{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraVenuesCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraVenuesCache_Set(t *testing.T) {
	c := newJraVenuesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraVenues)
	err := c.ICache.(JraVenuesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraVenuesCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraVenuesCache_Get(t *testing.T) {
	c := newJraVenuesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraVenues)
	err := c.ICache.(JraVenuesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraVenuesCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraVenuesCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraVenuesCache_MultiGet(t *testing.T) {
	c := newJraVenuesCache()
	defer c.Close()

	var testData []*model.JraVenues
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraVenues))
	}

	err := c.ICache.(JraVenuesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraVenuesCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraVenues))
	}
}

func Test_jraVenuesCache_MultiSet(t *testing.T) {
	c := newJraVenuesCache()
	defer c.Close()

	var testData []*model.JraVenues
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraVenues))
	}

	err := c.ICache.(JraVenuesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraVenuesCache_Del(t *testing.T) {
	c := newJraVenuesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraVenues)
	err := c.ICache.(JraVenuesCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraVenuesCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraVenuesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraVenues)
	err := c.ICache.(JraVenuesCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraVenuesCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraVenuesCache(t *testing.T) {
	c := NewJraVenuesCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraVenuesCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraVenuesCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
