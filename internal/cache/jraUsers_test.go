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

func newJraUsersCache() *gotest.Cache {
	record1 := &model.JraUsers{}
	record1.ID = 1
	record2 := &model.JraUsers{}
	record2.ID = 2
	testData := map[string]interface{}{
		utils.Uint64ToStr(record1.ID): record1,
		utils.Uint64ToStr(record2.ID): record2,
	}

	c := gotest.NewCache(testData)
	c.ICache = NewJraUsersCache(&database.CacheType{
		CType: "redis",
		Rdb:   c.RedisClient,
	})
	return c
}

func Test_jraUsersCache_Set(t *testing.T) {
	c := newJraUsersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraUsers)
	err := c.ICache.(JraUsersCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// nil data
	err = c.ICache.(JraUsersCache).Set(c.Ctx, 0, nil, time.Hour)
	assert.NoError(t, err)
}

func Test_jraUsersCache_Get(t *testing.T) {
	c := newJraUsersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraUsers)
	err := c.ICache.(JraUsersCache).Set(c.Ctx, record.ID, record, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraUsersCache).Get(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, record, got)

	// zero key error
	_, err = c.ICache.(JraUsersCache).Get(c.Ctx, 0)
	assert.Error(t, err)
}

func Test_jraUsersCache_MultiGet(t *testing.T) {
	c := newJraUsersCache()
	defer c.Close()

	var testData []*model.JraUsers
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraUsers))
	}

	err := c.ICache.(JraUsersCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ICache.(JraUsersCache).MultiGet(c.Ctx, c.GetIDs())
	if err != nil {
		t.Fatal(err)
	}

	expected := c.GetTestData()
	for k, v := range expected {
		assert.Equal(t, got[utils.StrToUint64(k)], v.(*model.JraUsers))
	}
}

func Test_jraUsersCache_MultiSet(t *testing.T) {
	c := newJraUsersCache()
	defer c.Close()

	var testData []*model.JraUsers
	for _, data := range c.TestDataSlice {
		testData = append(testData, data.(*model.JraUsers))
	}

	err := c.ICache.(JraUsersCache).MultiSet(c.Ctx, testData, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraUsersCache_Del(t *testing.T) {
	c := newJraUsersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraUsers)
	err := c.ICache.(JraUsersCache).Del(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func Test_jraUsersCache_SetCacheWithNotFound(t *testing.T) {
	c := newJraUsersCache()
	defer c.Close()

	record := c.TestDataSlice[0].(*model.JraUsers)
	err := c.ICache.(JraUsersCache).SetPlaceholder(c.Ctx, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := c.ICache.(JraUsersCache).IsPlaceholderErr(err)
	t.Log(b)
}

func TestNewJraUsersCache(t *testing.T) {
	c := NewJraUsersCache(&database.CacheType{
		CType: "",
	})
	assert.Nil(t, c)
	c = NewJraUsersCache(&database.CacheType{
		CType: "memory",
	})
	assert.NotNil(t, c)
	c = NewJraUsersCache(&database.CacheType{
		CType: "redis",
	})
	assert.NotNil(t, c)
}
