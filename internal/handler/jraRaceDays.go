package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/go-dev-frame/sponge/pkg/copier"
	"github.com/go-dev-frame/sponge/pkg/gin/middleware"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
	"github.com/go-dev-frame/sponge/pkg/logger"
	"github.com/go-dev-frame/sponge/pkg/utils"

	"jra/internal/cache"
	"jra/internal/dao"
	"jra/internal/database"
	"jra/internal/ecode"
	"jra/internal/model"
	"jra/internal/types"
)

var _ JraRaceDaysHandler = (*jraRaceDaysHandler)(nil)

// JraRaceDaysHandler defining the handler interface
type JraRaceDaysHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraRaceDaysHandler struct {
	iDao dao.JraRaceDaysDao
}

// NewJraRaceDaysHandler creating the handler interface
func NewJraRaceDaysHandler() JraRaceDaysHandler {
	return &jraRaceDaysHandler{
		iDao: dao.NewJraRaceDaysDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraRaceDaysCache(database.GetCacheType()),
		),
	}
}

// Create a new jraRaceDays
// @Summary Create a new jraRaceDays
// @Description Creates a new jraRaceDays entity using the provided data in the request body.
// @Tags jraRaceDays
// @Accept json
// @Produce json
// @Param data body types.CreateJraRaceDaysRequest true "jraRaceDays information"
// @Success 200 {object} types.CreateJraRaceDaysReply{}
// @Router /api/v1/jraRaceDays [post]
// @Security BearerAuth
func (h *jraRaceDaysHandler) Create(c *gin.Context) {
	form := &types.CreateJraRaceDaysRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraRaceDays := &model.JraRaceDays{}
	err = copier.Copy(jraRaceDays, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraRaceDays)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraRaceDays)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraRaceDays.ID})
}

// DeleteByID delete a jraRaceDays by id
// @Summary Delete a jraRaceDays by id
// @Description Deletes a existing jraRaceDays identified by the given id in the path.
// @Tags jraRaceDays
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraRaceDaysByIDReply{}
// @Router /api/v1/jraRaceDays/{id} [delete]
// @Security BearerAuth
func (h *jraRaceDaysHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraRaceDaysIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	err := h.iDao.DeleteByID(ctx, id)
	if err != nil {
		logger.Error("DeleteByID error", logger.Err(err), logger.Any("id", id), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// UpdateByID update a jraRaceDays by id
// @Summary Update a jraRaceDays by id
// @Description Updates the specified jraRaceDays by given id in the path, support partial update.
// @Tags jraRaceDays
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraRaceDaysByIDRequest true "jraRaceDays information"
// @Success 200 {object} types.UpdateJraRaceDaysByIDReply{}
// @Router /api/v1/jraRaceDays/{id} [put]
// @Security BearerAuth
func (h *jraRaceDaysHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraRaceDaysIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraRaceDaysByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraRaceDays := &model.JraRaceDays{}
	err = copier.Copy(jraRaceDays, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraRaceDays)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraRaceDays)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraRaceDays by id
// @Summary Get a jraRaceDays by id
// @Description Gets detailed information of a jraRaceDays specified by the given id in the path.
// @Tags jraRaceDays
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraRaceDaysByIDReply{}
// @Router /api/v1/jraRaceDays/{id} [get]
// @Security BearerAuth
func (h *jraRaceDaysHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraRaceDaysIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRaceDays, err := h.iDao.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			logger.Warn("GetByID not found", logger.Err(err), logger.Any("id", id), middleware.GCtxRequestIDField(c))
			response.Error(c, ecode.NotFound)
		} else {
			logger.Error("GetByID error", logger.Err(err), logger.Any("id", id), middleware.GCtxRequestIDField(c))
			response.Output(c, ecode.InternalServerError.ToHTTPCode())
		}
		return
	}

	data := &types.JraRaceDaysObjDetail{}
	err = copier.Copy(data, jraRaceDays)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraRaceDays)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraRaceDays": data})
}

// List get a paginated list of jraRaceDayss by custom conditions
// @Summary Get a paginated list of jraRaceDayss by custom conditions
// @Description Returns a paginated list of jraRaceDays based on query filters, including page number and size.
// @Tags jraRaceDays
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraRaceDayssReply{}
// @Router /api/v1/jraRaceDays/list [post]
// @Security BearerAuth
func (h *jraRaceDaysHandler) List(c *gin.Context) {
	form := &types.ListJraRaceDayssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRaceDayss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraRaceDayss(jraRaceDayss)
	if err != nil {
		response.Error(c, ecode.ErrListJraRaceDays)
		return
	}

	response.Success(c, gin.H{
		"jraRaceDayss": data,
		"total":        total,
	})
}

func getJraRaceDaysIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraRaceDays(jraRaceDays *model.JraRaceDays) (*types.JraRaceDaysObjDetail, error) {
	data := &types.JraRaceDaysObjDetail{}
	err := copier.Copy(data, jraRaceDays)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraRaceDayss(fromValues []*model.JraRaceDays) ([]*types.JraRaceDaysObjDetail, error) {
	toValues := []*types.JraRaceDaysObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraRaceDays(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
