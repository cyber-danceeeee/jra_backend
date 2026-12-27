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

var _ JraBetSettlementsHandler = (*jraBetSettlementsHandler)(nil)

// JraBetSettlementsHandler defining the handler interface
type JraBetSettlementsHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraBetSettlementsHandler struct {
	iDao dao.JraBetSettlementsDao
}

// NewJraBetSettlementsHandler creating the handler interface
func NewJraBetSettlementsHandler() JraBetSettlementsHandler {
	return &jraBetSettlementsHandler{
		iDao: dao.NewJraBetSettlementsDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraBetSettlementsCache(database.GetCacheType()),
		),
	}
}

// Create a new jraBetSettlements
// @Summary Create a new jraBetSettlements
// @Description Creates a new jraBetSettlements entity using the provided data in the request body.
// @Tags jraBetSettlements
// @Accept json
// @Produce json
// @Param data body types.CreateJraBetSettlementsRequest true "jraBetSettlements information"
// @Success 200 {object} types.CreateJraBetSettlementsReply{}
// @Router /api/v1/jraBetSettlements [post]
// @Security BearerAuth
func (h *jraBetSettlementsHandler) Create(c *gin.Context) {
	form := &types.CreateJraBetSettlementsRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraBetSettlements := &model.JraBetSettlements{}
	err = copier.Copy(jraBetSettlements, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraBetSettlements)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraBetSettlements)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraBetSettlements.ID})
}

// DeleteByID delete a jraBetSettlements by id
// @Summary Delete a jraBetSettlements by id
// @Description Deletes a existing jraBetSettlements identified by the given id in the path.
// @Tags jraBetSettlements
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraBetSettlementsByIDReply{}
// @Router /api/v1/jraBetSettlements/{id} [delete]
// @Security BearerAuth
func (h *jraBetSettlementsHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraBetSettlementsIDFromPath(c)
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

// UpdateByID update a jraBetSettlements by id
// @Summary Update a jraBetSettlements by id
// @Description Updates the specified jraBetSettlements by given id in the path, support partial update.
// @Tags jraBetSettlements
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraBetSettlementsByIDRequest true "jraBetSettlements information"
// @Success 200 {object} types.UpdateJraBetSettlementsByIDReply{}
// @Router /api/v1/jraBetSettlements/{id} [put]
// @Security BearerAuth
func (h *jraBetSettlementsHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraBetSettlementsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraBetSettlementsByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraBetSettlements := &model.JraBetSettlements{}
	err = copier.Copy(jraBetSettlements, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraBetSettlements)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraBetSettlements)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraBetSettlements by id
// @Summary Get a jraBetSettlements by id
// @Description Gets detailed information of a jraBetSettlements specified by the given id in the path.
// @Tags jraBetSettlements
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraBetSettlementsByIDReply{}
// @Router /api/v1/jraBetSettlements/{id} [get]
// @Security BearerAuth
func (h *jraBetSettlementsHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraBetSettlementsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraBetSettlements, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraBetSettlementsObjDetail{}
	err = copier.Copy(data, jraBetSettlements)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraBetSettlements)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraBetSettlements": data})
}

// List get a paginated list of jraBetSettlementss by custom conditions
// @Summary Get a paginated list of jraBetSettlementss by custom conditions
// @Description Returns a paginated list of jraBetSettlements based on query filters, including page number and size.
// @Tags jraBetSettlements
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraBetSettlementssReply{}
// @Router /api/v1/jraBetSettlements/list [post]
// @Security BearerAuth
func (h *jraBetSettlementsHandler) List(c *gin.Context) {
	form := &types.ListJraBetSettlementssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraBetSettlementss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraBetSettlementss(jraBetSettlementss)
	if err != nil {
		response.Error(c, ecode.ErrListJraBetSettlements)
		return
	}

	response.Success(c, gin.H{
		"jraBetSettlementss": data,
		"total":        total,
	})
}

func getJraBetSettlementsIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraBetSettlements(jraBetSettlements *model.JraBetSettlements) (*types.JraBetSettlementsObjDetail, error) {
	data := &types.JraBetSettlementsObjDetail{}
	err := copier.Copy(data, jraBetSettlements)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraBetSettlementss(fromValues []*model.JraBetSettlements) ([]*types.JraBetSettlementsObjDetail, error) {
	toValues := []*types.JraBetSettlementsObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraBetSettlements(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
