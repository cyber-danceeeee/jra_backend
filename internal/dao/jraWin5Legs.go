package dao

import (
	"context"
	"errors"

	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"

	"github.com/go-dev-frame/sponge/pkg/logger"
	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
	"github.com/go-dev-frame/sponge/pkg/utils"

	"jra/internal/cache"
	"jra/internal/database"
	"jra/internal/model"
)

var _ JraWin5LegsDao = (*jraWin5LegsDao)(nil)

// JraWin5LegsDao defining the dao interface
type JraWin5LegsDao interface {
	Create(ctx context.Context, table *model.JraWin5Legs) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraWin5Legs) error
	GetByID(ctx context.Context, id uint64) (*model.JraWin5Legs, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraWin5Legs, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraWin5Legs) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraWin5Legs) error
}

type jraWin5LegsDao struct {
	db    *gorm.DB
	cache cache.JraWin5LegsCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraWin5LegsDao creating the dao interface
func NewJraWin5LegsDao(db *gorm.DB, xCache cache.JraWin5LegsCache) JraWin5LegsDao {
	if xCache == nil {
		return &jraWin5LegsDao{db: db}
	}
	return &jraWin5LegsDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraWin5LegsDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraWin5Legs, insert the record and the id value is written back to the table
func (d *jraWin5LegsDao) Create(ctx context.Context, table *model.JraWin5Legs) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraWin5Legs by id
func (d *jraWin5LegsDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraWin5Legs{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraWin5Legs by id, support partial update
func (d *jraWin5LegsDao) UpdateByID(ctx context.Context, table *model.JraWin5Legs) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraWin5LegsDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraWin5Legs) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.RoundID != 0 {
		update["round_id"] = table.RoundID
	}
	if table.LegNumber != 0 {
		update["leg_number"] = table.LegNumber
	}
	if table.RaceID != 0 {
		update["race_id"] = table.RaceID
	}
	if table.ActiveMarker != 0 {
		update["active_marker"] = table.ActiveMarker
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraWin5Legs by id
func (d *jraWin5LegsDao) GetByID(ctx context.Context, id uint64) (*model.JraWin5Legs, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraWin5Legs{}
		err := d.db.WithContext(ctx).Where("id = ?", id).First(record).Error
		return record, err
	}

	// get from cache
	record, err := d.cache.Get(ctx, id)
	if err == nil {
		return record, nil
	}

	// get from database
	if errors.Is(err, database.ErrCacheNotFound) {
		// for the same id, prevent high concurrent simultaneous access to database
		val, err, _ := d.sfg.Do(utils.Uint64ToStr(id), func() (interface{}, error) { //nolint
			table := &model.JraWin5Legs{}
			err = d.db.WithContext(ctx).Where("id = ?", id).First(table).Error
			if err != nil {
				if errors.Is(err, database.ErrRecordNotFound) {
					// set placeholder cache to prevent cache penetration, default expiration time 10 minutes
					if err = d.cache.SetPlaceholder(ctx, id); err != nil {
						logger.Warn("cache.SetPlaceholder error", logger.Err(err), logger.Any("id", id))
					}
					return nil, database.ErrRecordNotFound
				}
				return nil, err
			}
			// set cache
			if err = d.cache.Set(ctx, id, table, cache.JraWin5LegsExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraWin5Legs)
		if !ok {
			return nil, database.ErrRecordNotFound
		}
		return table, nil
	}

	if d.cache.IsPlaceholderErr(err) {
		return nil, database.ErrRecordNotFound
	}

	return nil, err
}

// GetByColumns get a paginated list of jraWin5Legss by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraWin5LegsDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraWin5Legs, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraWin5LegsColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraWin5Legs{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraWin5Legs{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraWin5LegsDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraWin5Legs) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraWin5LegsDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraWin5Legs{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraWin5LegsDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraWin5Legs) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
