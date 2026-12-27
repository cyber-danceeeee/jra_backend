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

var _ JraBetOrderLinesDao = (*jraBetOrderLinesDao)(nil)

// JraBetOrderLinesDao defining the dao interface
type JraBetOrderLinesDao interface {
	Create(ctx context.Context, table *model.JraBetOrderLines) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraBetOrderLines) error
	GetByID(ctx context.Context, id uint64) (*model.JraBetOrderLines, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraBetOrderLines, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrderLines) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrderLines) error
}

type jraBetOrderLinesDao struct {
	db    *gorm.DB
	cache cache.JraBetOrderLinesCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraBetOrderLinesDao creating the dao interface
func NewJraBetOrderLinesDao(db *gorm.DB, xCache cache.JraBetOrderLinesCache) JraBetOrderLinesDao {
	if xCache == nil {
		return &jraBetOrderLinesDao{db: db}
	}
	return &jraBetOrderLinesDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraBetOrderLinesDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraBetOrderLines, insert the record and the id value is written back to the table
func (d *jraBetOrderLinesDao) Create(ctx context.Context, table *model.JraBetOrderLines) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraBetOrderLines by id
func (d *jraBetOrderLinesDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraBetOrderLines{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraBetOrderLines by id, support partial update
func (d *jraBetOrderLinesDao) UpdateByID(ctx context.Context, table *model.JraBetOrderLines) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraBetOrderLinesDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraBetOrderLines) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.OrderID != 0 {
		update["order_id"] = table.OrderID
	}
	if table.LineNumber != 0 {
		update["line_number"] = table.LineNumber
	}
	if table.RaceID != 0 {
		update["race_id"] = table.RaceID
	}
	if table.Win5RoundID != 0 {
		update["win5_round_id"] = table.Win5RoundID
	}
	if table.BetTypeCode != "" {
		update["bet_type_code"] = table.BetTypeCode
	}
	if table.MethodCode != "" {
		update["method_code"] = table.MethodCode
	}
	if table.Selection != nil {
		update["selection"] = table.Selection
	}
	if table.CombinationKey != "" {
		update["combination_key"] = table.CombinationKey
	}
	if table.StakeYen != 0 {
		update["stake_yen"] = table.StakeYen
	}
	if table.Status != "" {
		update["status"] = table.Status
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraBetOrderLines by id
func (d *jraBetOrderLinesDao) GetByID(ctx context.Context, id uint64) (*model.JraBetOrderLines, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraBetOrderLines{}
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
			table := &model.JraBetOrderLines{}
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
			if err = d.cache.Set(ctx, id, table, cache.JraBetOrderLinesExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraBetOrderLines)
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

// GetByColumns get a paginated list of jraBetOrderLiness by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraBetOrderLinesDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraBetOrderLines, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraBetOrderLinesColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraBetOrderLines{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraBetOrderLines{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraBetOrderLinesDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrderLines) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraBetOrderLinesDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraBetOrderLines{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraBetOrderLinesDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrderLines) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
