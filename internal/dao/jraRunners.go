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

var _ JraRunnersDao = (*jraRunnersDao)(nil)

// JraRunnersDao defining the dao interface
type JraRunnersDao interface {
	Create(ctx context.Context, table *model.JraRunners) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraRunners) error
	GetByID(ctx context.Context, id uint64) (*model.JraRunners, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraRunners, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRunners) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRunners) error
}

type jraRunnersDao struct {
	db    *gorm.DB
	cache cache.JraRunnersCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraRunnersDao creating the dao interface
func NewJraRunnersDao(db *gorm.DB, xCache cache.JraRunnersCache) JraRunnersDao {
	if xCache == nil {
		return &jraRunnersDao{db: db}
	}
	return &jraRunnersDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraRunnersDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraRunners, insert the record and the id value is written back to the table
func (d *jraRunnersDao) Create(ctx context.Context, table *model.JraRunners) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraRunners by id
func (d *jraRunnersDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraRunners{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraRunners by id, support partial update
func (d *jraRunnersDao) UpdateByID(ctx context.Context, table *model.JraRunners) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraRunnersDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraRunners) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.RaceID != 0 {
		update["race_id"] = table.RaceID
	}
	if table.HorseNumber != 0 {
		update["horse_number"] = table.HorseNumber
	}
	if table.FrameNumber != 0 {
		update["frame_number"] = table.FrameNumber
	}
	if table.HorseName != "" {
		update["horse_name"] = table.HorseName
	}
	if table.Status != "" {
		update["status"] = table.Status
	}
	if table.ActiveMarker != 0 {
		update["active_marker"] = table.ActiveMarker
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraRunners by id
func (d *jraRunnersDao) GetByID(ctx context.Context, id uint64) (*model.JraRunners, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraRunners{}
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
			table := &model.JraRunners{}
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
			if err = d.cache.Set(ctx, id, table, cache.JraRunnersExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraRunners)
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

// GetByColumns get a paginated list of jraRunnerss by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraRunnersDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraRunners, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraRunnersColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraRunners{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraRunners{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraRunnersDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRunners) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraRunnersDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraRunners{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraRunnersDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRunners) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
