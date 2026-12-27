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

var _ JraRaceBetTypesDao = (*jraRaceBetTypesDao)(nil)

// JraRaceBetTypesDao defining the dao interface
type JraRaceBetTypesDao interface {
	Create(ctx context.Context, table *model.JraRaceBetTypes) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraRaceBetTypes) error
	GetByID(ctx context.Context, id uint64) (*model.JraRaceBetTypes, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraRaceBetTypes, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaceBetTypes) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaceBetTypes) error
}

type jraRaceBetTypesDao struct {
	db    *gorm.DB
	cache cache.JraRaceBetTypesCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraRaceBetTypesDao creating the dao interface
func NewJraRaceBetTypesDao(db *gorm.DB, xCache cache.JraRaceBetTypesCache) JraRaceBetTypesDao {
	if xCache == nil {
		return &jraRaceBetTypesDao{db: db}
	}
	return &jraRaceBetTypesDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraRaceBetTypesDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraRaceBetTypes, insert the record and the id value is written back to the table
func (d *jraRaceBetTypesDao) Create(ctx context.Context, table *model.JraRaceBetTypes) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraRaceBetTypes by id
func (d *jraRaceBetTypesDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraRaceBetTypes{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraRaceBetTypes by id, support partial update
func (d *jraRaceBetTypesDao) UpdateByID(ctx context.Context, table *model.JraRaceBetTypes) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraRaceBetTypesDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraRaceBetTypes) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.RaceID != 0 {
		update["race_id"] = table.RaceID
	}
	if table.BetTypeCode != "" {
		update["bet_type_code"] = table.BetTypeCode
	}
	if table.SaleStatus != "" {
		update["sale_status"] = table.SaleStatus
	}
	if table.MinUnitYen != 0 {
		update["min_unit_yen"] = table.MinUnitYen
	}
	if table.CloseAt != nil && table.CloseAt.IsZero() == false {
		update["close_at"] = table.CloseAt
	}
	if table.ActiveMarker != 0 {
		update["active_marker"] = table.ActiveMarker
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraRaceBetTypes by id
func (d *jraRaceBetTypesDao) GetByID(ctx context.Context, id uint64) (*model.JraRaceBetTypes, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraRaceBetTypes{}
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
			table := &model.JraRaceBetTypes{}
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
			if err = d.cache.Set(ctx, id, table, cache.JraRaceBetTypesExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraRaceBetTypes)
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

// GetByColumns get a paginated list of jraRaceBetTypess by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraRaceBetTypesDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraRaceBetTypes, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraRaceBetTypesColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraRaceBetTypes{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraRaceBetTypes{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraRaceBetTypesDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaceBetTypes) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraRaceBetTypesDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraRaceBetTypes{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraRaceBetTypesDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraRaceBetTypes) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
