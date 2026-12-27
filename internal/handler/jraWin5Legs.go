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

var _ JraWin5LegsHandler = (*jraWin5LegsHandler)(nil)

// JraWin5LegsHandler defining the handler interface
type JraWin5LegsHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraWin5LegsHandler struct {
	iDao dao.JraWin5LegsDao
}

// NewJraWin5LegsHandler creating the handler interface
func NewJraWin5LegsHandler() JraWin5LegsHandler {
	return &jraWin5LegsHandler{
		iDao: dao.NewJraWin5LegsDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraWin5LegsCache(database.GetCacheType()),
		),
	}
}

// Create a new jraWin5Legs
// @Summary Create a new jraWin5Legs
// @Description Creates a new jraWin5Legs entity using the provided data in the request body.
// @Tags jraWin5Legs
// @Accept json
// @Produce json
// @Param data body types.CreateJraWin5LegsRequest true "jraWin5Legs information"
// @Success 200 {object} types.CreateJraWin5LegsReply{}
// @Router /api/v1/jraWin5Legs [post]
// @Security BearerAuth
func (h *jraWin5LegsHandler) Create(c *gin.Context) {
	form := &types.CreateJraWin5LegsRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraWin5Legs := &model.JraWin5Legs{}
	err = copier.Copy(jraWin5Legs, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraWin5Legs)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraWin5Legs)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraWin5Legs.ID})
}

// DeleteByID delete a jraWin5Legs by id
// @Summary Delete a jraWin5Legs by id
// @Description Deletes a existing jraWin5Legs identified by the given id in the path.
// @Tags jraWin5Legs
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraWin5LegsByIDReply{}
// @Router /api/v1/jraWin5Legs/{id} [delete]
// @Security BearerAuth
func (h *jraWin5LegsHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraWin5LegsIDFromPath(c)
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

// UpdateByID update a jraWin5Legs by id
// @Summary Update a jraWin5Legs by id
// @Description Updates the specified jraWin5Legs by given id in the path, support partial update.
// @Tags jraWin5Legs
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraWin5LegsByIDRequest true "jraWin5Legs information"
// @Success 200 {object} types.UpdateJraWin5LegsByIDReply{}
// @Router /api/v1/jraWin5Legs/{id} [put]
// @Security BearerAuth
func (h *jraWin5LegsHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraWin5LegsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraWin5LegsByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraWin5Legs := &model.JraWin5Legs{}
	err = copier.Copy(jraWin5Legs, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraWin5Legs)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraWin5Legs)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraWin5Legs by id
// @Summary Get a jraWin5Legs by id
// @Description Gets detailed information of a jraWin5Legs specified by the given id in the path.
// @Tags jraWin5Legs
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraWin5LegsByIDReply{}
// @Router /api/v1/jraWin5Legs/{id} [get]
// @Security BearerAuth
func (h *jraWin5LegsHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraWin5LegsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraWin5Legs, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraWin5LegsObjDetail{}
	err = copier.Copy(data, jraWin5Legs)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraWin5Legs)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraWin5Legs": data})
}

// List get a paginated list of jraWin5Legss by custom conditions
// @Summary Get a paginated list of jraWin5Legss by custom conditions
// @Description Returns a paginated list of jraWin5Legs based on query filters, including page number and size.
// @Tags jraWin5Legs
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraWin5LegssReply{}
// @Router /api/v1/jraWin5Legs/list [post]
// @Security BearerAuth
func (h *jraWin5LegsHandler) List(c *gin.Context) {
	form := &types.ListJraWin5LegssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraWin5Legss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraWin5Legss(jraWin5Legss)
	if err != nil {
		response.Error(c, ecode.ErrListJraWin5Legs)
		return
	}

	response.Success(c, gin.H{
		"jraWin5Legss": data,
		"total":        total,
	})
}

func getJraWin5LegsIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraWin5Legs(jraWin5Legs *model.JraWin5Legs) (*types.JraWin5LegsObjDetail, error) {
	data := &types.JraWin5LegsObjDetail{}
	err := copier.Copy(data, jraWin5Legs)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraWin5Legss(fromValues []*model.JraWin5Legs) ([]*types.JraWin5LegsObjDetail, error) {
	toValues := []*types.JraWin5LegsObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraWin5Legs(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
