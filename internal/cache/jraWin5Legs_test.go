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

func newJraWin5LegsCache() *gotest.Cache {
	record1 := &model.JraWin5Legs{}
	record1.ID = 1
	record2 := &model.JraWin5Legs{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraWin5LegsCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraWin5LegsCache_Set(t *testing.T) {
	c := newJraWin5LegsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraWin5Legs)
	err := c.ICache.(JraWin5LegsCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraWin5LegsCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraWin5LegsCache_Get(t *testing.T) {
	c := newJraWin5LegsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraWin5Legs)
	err := c.ICache.(JraWin5LegsCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraWin5LegsCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraWin5LegsCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraWin5LegsCache_MultiGet(t *testing.T) {
	c := newJraWin5LegsCache()
	defer c.Close()

	var testData []*model.JraWin5Legs
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraWin5Legs))
	}

	err := c.ICache.(JraWin5LegsCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraWin5LegsCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraWin5Legs))
	}
}

func Test_jraWin5LegsCache_MultiSet(t *testing.T) {
	c := newJraWin5LegsCache()
	defer c.Close()

	var testData []*model.JraWin5Legs
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraWin5Legs))
	}

	err := c.ICache.(JraWin5LegsCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraWin5LegsCache_Del(t *testing.T) {
	c := newJraWin5LegsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraWin5Legs)
	err := c.ICache.(JraWin5LegsCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraWin5LegsCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraWin5LegsCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraWin5Legs)
	err := c.ICache.(JraWin5LegsCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraWin5LegsCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraWin5LegsCache(t *testing.T) {
	c := NewJraWin5LegsCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraWin5LegsCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraWin5LegsCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
