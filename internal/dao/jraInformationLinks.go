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

var _ JraInformationLinksDao = (*jraInformationLinksDao)(nil)

// JraInformationLinksDao defining the dao interface
type JraInformationLinksDao interface {
	Create(ctx context.Context, table *model.JraInformationLinks) error
	DeleteByID(ctx context.Context, id uint64) error
	UpdateByID(ctx context.Context, table *model.JraInformationLinks) error
	GetByID(ctx context.Context, id uint64) (*model.JraInformationLinks, error)
	GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraInformationLinks, int64, error)

	CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraInformationLinks) (uint64, error)
	DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error
	UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraInformationLinks) error
}

type jraInformationLinksDao struct {
	db    *gorm.DB
	cache cache.JraInformationLinksCache // if nil, the cache is not used.
	sfg   *singleflight.Group    // if cache is nil, the sfg is not used.
}

// NewJraInformationLinksDao creating the dao interface
func NewJraInformationLinksDao(db *gorm.DB, xCache cache.JraInformationLinksCache) JraInformationLinksDao {
	if xCache == nil {
		return &jraInformationLinksDao{db: db}
	}
	return &jraInformationLinksDao{
		db:    db,
		cache: xCache,
		sfg:   new(singleflight.Group),
	}
}

func (d *jraInformationLinksDao) deleteCache(ctx context.Context, id uint64) error {
	if d.cache != nil {
		return d.cache.Del(ctx, id)
	}
	return nil
}

// Create a new jraInformationLinks, insert the record and the id value is written back to the table
func (d *jraInformationLinksDao) Create(ctx context.Context, table *model.JraInformationLinks) error {
	return d.db.WithContext(ctx).Create(table).Error
}

// DeleteByID delete a jraInformationLinks by id
func (d *jraInformationLinksDao) DeleteByID(ctx context.Context, id uint64) error {
	err := d.db.WithContext(ctx).Where("id = ?", id).Delete(&model.JraInformationLinks{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByID update a jraInformationLinks by id, support partial update
func (d *jraInformationLinksDao) UpdateByID(ctx context.Context, table *model.JraInformationLinks) error {
	err := d.updateDataByID(ctx, d.db, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}

func (d *jraInformationLinksDao) updateDataByID(ctx context.Context, db *gorm.DB, table *model.JraInformationLinks) error {
	if table.ID < 1 {
		return errors.New("id cannot be 0")
	}

	update := map[string]interface{}{}
	
	if table.SectionKey != "" {
		update["section_key"] = table.SectionKey
	}
	if table.LinkKey != "" {
		update["link_key"] = table.LinkKey
	}
	if table.Label != "" {
		update["label"] = table.Label
	}
	if table.TargetURL != "" {
		update["target_url"] = table.TargetURL
	}
	if table.OpensNewTab != nil {
		update["opens_new_tab"] = table.OpensNewTab
	}
	if table.SortOrder != 0 {
		update["sort_order"] = table.SortOrder
	}
	if table.ActiveFrom != nil && table.ActiveFrom.IsZero() == false {
		update["active_from"] = table.ActiveFrom
	}
	if table.ActiveTo != nil && table.ActiveTo.IsZero() == false {
		update["active_to"] = table.ActiveTo
	}
	if table.ActiveMarker != 0 {
		update["active_marker"] = table.ActiveMarker
	}
	

	return db.WithContext(ctx).Model(table).Updates(update).Error
}

// GetByID get a jraInformationLinks by id
func (d *jraInformationLinksDao) GetByID(ctx context.Context, id uint64) (*model.JraInformationLinks, error) {
	// no cache
	if d.cache == nil {
		record := &model.JraInformationLinks{}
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
			table := &model.JraInformationLinks{}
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
			if err = d.cache.Set(ctx, id, table, cache.JraInformationLinksExpireTime); err != nil {
				logger.Warn("cache.Set error", logger.Err(err), logger.Any("id", id))
			}
			return table, nil
		})
		if err != nil {
			return nil, err
		}
		table, ok := val.(*model.JraInformationLinks)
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

// GetByColumns get a paginated list of jraInformationLinkss by custom conditions.
// For more details, please refer to https://go-sponge.com/component/data/custom-page-query.html
func (d *jraInformationLinksDao) GetByColumns(ctx context.Context, params *query.Params) ([]*model.JraInformationLinks, int64, error) {
	queryStr, args, err := params.ConvertToGormConditions(query.WithWhitelistNames(model.JraInformationLinksColumnNames))
	if err != nil {
		return nil, 0, errors.New("query params error: " + err.Error())
	}

	var total int64
	if params.Sort != "ignore count" { // determine if count is required
		err = d.db.WithContext(ctx).Model(&model.JraInformationLinks{}).Where(queryStr, args...).Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		if total == 0 {
			return nil, total, nil
		}
	}

	records := []*model.JraInformationLinks{}
	order, limit, offset := params.ConvertToPage()
	err = d.db.WithContext(ctx).Order(order).Limit(limit).Offset(offset).Where(queryStr, args...).Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, err
}

// CreateByTx create a record in the database using the provided transaction
func (d *jraInformationLinksDao) CreateByTx(ctx context.Context, tx *gorm.DB, table *model.JraInformationLinks) (uint64, error) {
	err := tx.WithContext(ctx).Create(table).Error
	return table.ID, err
}

// DeleteByTx delete a record by id in the database using the provided transaction
func (d *jraInformationLinksDao) DeleteByTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	err := tx.WithContext(ctx).Where("id = ?", id).Delete(&model.JraInformationLinks{}).Error
	if err != nil {
		return err
	}

	// delete cache
	_ = d.deleteCache(ctx, id)

	return nil
}

// UpdateByTx update a record by id in the database using the provided transaction
func (d *jraInformationLinksDao) UpdateByTx(ctx context.Context, tx *gorm.DB, table *model.JraInformationLinks) error {
	err := d.updateDataByID(ctx, tx, table)

	// delete cache
	_ = d.deleteCache(ctx, table.ID)

	return err
}
