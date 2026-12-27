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

var _ JraRacesDao = (*jraRacesDao)(nil)

// JraRacesDao defining the dao interface
type JraRacesDao interface {
	Create(ctx context.Context, table *model.JraRaces) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraRaces) error
	GetByID(ctx context.Context, id uint64) (*model.JraRaces, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraRaces, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaces) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaces) error
}

type jraRacesDao struct {
	db    *gorm.DB
	cache cache.JraRacesCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraRacesDao creating the dao interface
func NewJraRacesDao(db *gorm.DB, xCache cache.JraRacesCache) JraRacesDao {
	if xCache == nil {
		return &jraRacesDao{db: db}
	}
	return &jraRacesDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraRacesDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraRaces, insert the record and the id value is written back to the table
func (d *jraRacesDao) Create(ctx context.Context, table *model.JraRaces) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraRaces by id
func (d *jraRacesDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraRaces{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraRaces by id, support partial update
func (d *jraRacesDao) UpdateByID(ctx context.Context, table *model.JraRaces) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraRacesDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraRaces) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.MeetingID != 0 {
		update["meeting_id"] = table.MeetingID
	}
	if table.RaceNumber != 0 {
		update["race_number"] = table.RaceNumber
	}
	if table.Name != "" {
		update["name"] = table.Name
	}
	if table.Grade != "" {
		update["grade"] = table.Grade
	}
	if table.SalesCloseAt != nil && table.SalesCloseAt.IsZero() == false {
		update["sales_close_at"] = table.SalesCloseAt
	}
	if table.PostTime != nil && table.PostTime.IsZero() == false {
		update["post_time"] = table.PostTime
	}
	if table.Status != "" {
		update["status"] = table.Status
	}
	if table.Version != 0 {
		update["version"] = table.Version
	}
	if table.ActiveMarker != 0 {
		update["active_marker"] = table.ActiveMarker
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraRaces by id
func (d *jraRacesDao) GetByID(ctx context.Context, id uint64) (*model.JraRaces, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraRaces{}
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
			table := &model.JraRaces{}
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
			if err = d.cache.Set(ctx, id, table, cache.JraRacesExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraRaces)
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

// GetByColumns get a paginated list of jraRacess by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraRacesDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraRaces, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraRacesColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraRaces{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraRaces{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraRacesDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaces) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraRacesDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraRaces{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraRacesDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaces) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
