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

var _ JraRaceBetTypesHandler = (*jraRaceBetTypesHandler)(nil)

// JraRaceBetTypesHandler defining the handler interface
type JraRaceBetTypesHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraRaceBetTypesHandler struct {
	iDao dao.JraRaceBetTypesDao
}

// NewJraRaceBetTypesHandler creating the handler interface
func NewJraRaceBetTypesHandler() JraRaceBetTypesHandler {
	return &jraRaceBetTypesHandler{
		iDao: dao.NewJraRaceBetTypesDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraRaceBetTypesCache(database.GetCacheType()),
		),
	}
}

// Create a new jraRaceBetTypes
// @Summary Create a new jraRaceBetTypes
// @Description Creates a new jraRaceBetTypes entity using the provided data in the request body.
// @Tags jraRaceBetTypes
// @Accept json
// @Produce json
// @Param data body types.CreateJraRaceBetTypesRequest true "jraRaceBetTypes information"
// @Success 200 {object} types.CreateJraRaceBetTypesReply{}
// @Router /api/v1/jraRaceBetTypes [post]
// @Security BearerAuth
func (h *jraRaceBetTypesHandler) Create(c *gin.Context) {
	form := &types.CreateJraRaceBetTypesRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraRaceBetTypes := &model.JraRaceBetTypes{}
	err = copier.Copy(jraRaceBetTypes, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraRaceBetTypes)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraRaceBetTypes)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraRaceBetTypes.ID})
}

// DeleteByID delete a jraRaceBetTypes by id
// @Summary Delete a jraRaceBetTypes by id
// @Description Deletes a existing jraRaceBetTypes identified by the given id in the path.
// @Tags jraRaceBetTypes
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraRaceBetTypesByIDReply{}
// @Router /api/v1/jraRaceBetTypes/{id} [delete]
// @Security BearerAuth
func (h *jraRaceBetTypesHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraRaceBetTypesIDFromPath(c)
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

// UpdateByID update a jraRaceBetTypes by id
// @Summary Update a jraRaceBetTypes by id
// @Description Updates the specified jraRaceBetTypes by given id in the path, support partial update.
// @Tags jraRaceBetTypes
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraRaceBetTypesByIDRequest true "jraRaceBetTypes information"
// @Success 200 {object} types.UpdateJraRaceBetTypesByIDReply{}
// @Router /api/v1/jraRaceBetTypes/{id} [put]
// @Security BearerAuth
func (h *jraRaceBetTypesHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraRaceBetTypesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraRaceBetTypesByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraRaceBetTypes := &model.JraRaceBetTypes{}
	err = copier.Copy(jraRaceBetTypes, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraRaceBetTypes)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraRaceBetTypes)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraRaceBetTypes by id
// @Summary Get a jraRaceBetTypes by id
// @Description Gets detailed information of a jraRaceBetTypes specified by the given id in the path.
// @Tags jraRaceBetTypes
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraRaceBetTypesByIDReply{}
// @Router /api/v1/jraRaceBetTypes/{id} [get]
// @Security BearerAuth
func (h *jraRaceBetTypesHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraRaceBetTypesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRaceBetTypes, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraRaceBetTypesObjDetail{}
	err = copier.Copy(data, jraRaceBetTypes)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraRaceBetTypes)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraRaceBetTypes": data})
}

// List get a paginated list of jraRaceBetTypess by custom conditions
// @Summary Get a paginated list of jraRaceBetTypess by custom conditions
// @Description Returns a paginated list of jraRaceBetTypes based on query filters, including page number and size.
// @Tags jraRaceBetTypes
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraRaceBetTypessReply{}
// @Router /api/v1/jraRaceBetTypes/list [post]
// @Security BearerAuth
func (h *jraRaceBetTypesHandler) List(c *gin.Context) {
	form := &types.ListJraRaceBetTypessRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRaceBetTypess, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraRaceBetTypess(jraRaceBetTypess)
	if err != nil {
		response.Error(c, ecode.ErrListJraRaceBetTypes)
		return
	}

	response.Success(c, gin.H{
		"jraRaceBetTypess": data,
		"total":        total,
	})
}

func getJraRaceBetTypesIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraRaceBetTypes(jraRaceBetTypes *model.JraRaceBetTypes) (*types.JraRaceBetTypesObjDetail, error) {
	data := &types.JraRaceBetTypesObjDetail{}
	err := copier.Copy(data, jraRaceBetTypes)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraRaceBetTypess(fromValues []*model.JraRaceBetTypes) ([]*types.JraRaceBetTypesObjDetail, error) {
	toValues := []*types.JraRaceBetTypesObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraRaceBetTypes(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
