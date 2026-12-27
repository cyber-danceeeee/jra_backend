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

var _ JraMeetingsHandler = (*jraMeetingsHandler)(nil)

// JraMeetingsHandler defining the handler interface
type JraMeetingsHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraMeetingsHandler struct {
	iDao dao.JraMeetingsDao
}

// NewJraMeetingsHandler creating the handler interface
func NewJraMeetingsHandler() JraMeetingsHandler {
	return &jraMeetingsHandler{
		iDao: dao.NewJraMeetingsDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraMeetingsCache(database.GetCacheType()),
		),
	}
}

// Create a new jraMeetings
// @Summary Create a new jraMeetings
// @Description Creates a new jraMeetings entity using the provided data in the request body.
// @Tags jraMeetings
// @Accept json
// @Produce json
// @Param data body types.CreateJraMeetingsRequest true "jraMeetings information"
// @Success 200 {object} types.CreateJraMeetingsReply{}
// @Router /api/v1/jraMeetings [post]
// @Security BearerAuth
func (h *jraMeetingsHandler) Create(c *gin.Context) {
	form := &types.CreateJraMeetingsRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraMeetings := &model.JraMeetings{}
	err = copier.Copy(jraMeetings, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraMeetings)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraMeetings)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraMeetings.ID})
}

// DeleteByID delete a jraMeetings by id
// @Summary Delete a jraMeetings by id
// @Description Deletes a existing jraMeetings identified by the given id in the path.
// @Tags jraMeetings
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraMeetingsByIDReply{}
// @Router /api/v1/jraMeetings/{id} [delete]
// @Security BearerAuth
func (h *jraMeetingsHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraMeetingsIDFromPath(c)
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

// UpdateByID update a jraMeetings by id
// @Summary Update a jraMeetings by id
// @Description Updates the specified jraMeetings by given id in the path, support partial update.
// @Tags jraMeetings
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraMeetingsByIDRequest true "jraMeetings information"
// @Success 200 {object} types.UpdateJraMeetingsByIDReply{}
// @Router /api/v1/jraMeetings/{id} [put]
// @Security BearerAuth
func (h *jraMeetingsHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraMeetingsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraMeetingsByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraMeetings := &model.JraMeetings{}
	err = copier.Copy(jraMeetings, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraMeetings)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraMeetings)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraMeetings by id
// @Summary Get a jraMeetings by id
// @Description Gets detailed information of a jraMeetings specified by the given id in the path.
// @Tags jraMeetings
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraMeetingsByIDReply{}
// @Router /api/v1/jraMeetings/{id} [get]
// @Security BearerAuth
func (h *jraMeetingsHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraMeetingsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraMeetings, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraMeetingsObjDetail{}
	err = copier.Copy(data, jraMeetings)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraMeetings)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraMeetings": data})
}

// List get a paginated list of jraMeetingss by custom conditions
// @Summary Get a paginated list of jraMeetingss by custom conditions
// @Description Returns a paginated list of jraMeetings based on query filters, including page number and size.
// @Tags jraMeetings
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraMeetingssReply{}
// @Router /api/v1/jraMeetings/list [post]
// @Security BearerAuth
func (h *jraMeetingsHandler) List(c *gin.Context) {
	form := &types.ListJraMeetingssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraMeetingss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraMeetingss(jraMeetingss)
	if err != nil {
		response.Error(c, ecode.ErrListJraMeetings)
		return
	}

	response.Success(c, gin.H{
		"jraMeetingss": data,
		"total":        total,
	})
}

func getJraMeetingsIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraMeetings(jraMeetings *model.JraMeetings) (*types.JraMeetingsObjDetail, error) {
	data := &types.JraMeetingsObjDetail{}
	err := copier.Copy(data, jraMeetings)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraMeetingss(fromValues []*model.JraMeetings) ([]*types.JraMeetingsObjDetail, error) {
	toValues := []*types.JraMeetingsObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraMeetings(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
