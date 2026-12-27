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

func newJraRacesCache() *gotest.Cache {
	record1 := &model.JraRaces{}
	record1.ID = 1
	record2 := &model.JraRaces{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraRacesCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraRacesCache_Set(t *testing.T) {
	c := newJraRacesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaces)
	err := c.ICache.(JraRacesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraRacesCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraRacesCache_Get(t *testing.T) {
	c := newJraRacesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaces)
	err := c.ICache.(JraRacesCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraRacesCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraRacesCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraRacesCache_MultiGet(t *testing.T) {
	c := newJraRacesCache()
	defer c.Close()

	var testData []*model.JraRaces
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraRaces))
	}

	err := c.ICache.(JraRacesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraRacesCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraRaces))
	}
}

func Test_jraRacesCache_MultiSet(t *testing.T) {
	c := newJraRacesCache()
	defer c.Close()

	var testData []*model.JraRaces
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraRaces))
	}

	err := c.ICache.(JraRacesCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraRacesCache_Del(t *testing.T) {
	c := newJraRacesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaces)
	err := c.ICache.(JraRacesCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraRacesCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraRacesCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraRaces)
	err := c.ICache.(JraRacesCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraRacesCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraRacesCache(t *testing.T) {
	c := NewJraRacesCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraRacesCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraRacesCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
