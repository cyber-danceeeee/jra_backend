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

var _ JraBetOrdersDao = (*jraBetOrdersDao)(nil)

// JraBetOrdersDao defining the dao interface
type JraBetOrdersDao interface {
	Create(ctx context.Context, table *model.JraBetOrders) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraBetOrders) error
	GetByID(ctx context.Context, id uint64) (*model.JraBetOrders, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraBetOrders, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrders) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrders) error
}

type jraBetOrdersDao struct {
	db    *gorm.DB
	cache cache.JraBetOrdersCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraBetOrdersDao creating the dao interface
func NewJraBetOrdersDao(db *gorm.DB, xCache cache.JraBetOrdersCache) JraBetOrdersDao {
	if xCache == nil {
		return &jraBetOrdersDao{db: db}
	}
	return &jraBetOrdersDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraBetOrdersDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraBetOrders, insert the record and the id value is written back to the table
func (d *jraBetOrdersDao) Create(ctx context.Context, table *model.JraBetOrders) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraBetOrders by id
func (d *jraBetOrdersDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraBetOrders{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraBetOrders by id, support partial update
func (d *jraBetOrdersDao) UpdateByID(ctx context.Context, table *model.JraBetOrders) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraBetOrdersDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraBetOrders) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.UserID != 0 {
		update["user_id"] = table.UserID
	}
	if table.ClientRequestID != "" {
		update["client_request_id"] = table.ClientRequestID
	}
	if table.Kind != "" {
		update["kind"] = table.Kind
	}
	if table.Status != "" {
		update["status"] = table.Status
	}
	if table.SourceSystem != "" {
		update["source_system"] = table.SourceSystem
	}
	if table.QuotedAt != nil && table.QuotedAt.IsZero() == false {
		update["quoted_at"] = table.QuotedAt
	}
	if table.SubmittedAt != nil && table.SubmittedAt.IsZero() == false {
		update["submitted_at"] = table.SubmittedAt
	}
	if table.ReceiptNumber != "" {
		update["receipt_number"] = table.ReceiptNumber
	}
	if table.TotalYen != 0 {
		update["total_yen"] = table.TotalYen
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraBetOrders by id
func (d *jraBetOrdersDao) GetByID(ctx context.Context, id uint64) (*model.JraBetOrders, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraBetOrders{}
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
			table := &model.JraBetOrders{}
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
			if err = d.cache.Set(ctx, id, table, cache.JraBetOrdersExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraBetOrders)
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

// GetByColumns get a paginated list of jraBetOrderss by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraBetOrdersDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraBetOrders, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraBetOrdersColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraBetOrders{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraBetOrders{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraBetOrdersDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrders) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraBetOrdersDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraBetOrders{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraBetOrdersDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraBetOrders) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
