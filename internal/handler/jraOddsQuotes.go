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

var _ JraOddsQuotesHandler = (*jraOddsQuotesHandler)(nil)

// JraOddsQuotesHandler defining the handler interface
type JraOddsQuotesHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraOddsQuotesHandler struct {
	iDao dao.JraOddsQuotesDao
}

// NewJraOddsQuotesHandler creating the handler interface
func NewJraOddsQuotesHandler() JraOddsQuotesHandler {
	return &jraOddsQuotesHandler{
		iDao: dao.NewJraOddsQuotesDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraOddsQuotesCache(database.GetCacheType()),
		),
	}
}

// Create a new jraOddsQuotes
// @Summary Create a new jraOddsQuotes
// @Description Creates a new jraOddsQuotes entity using the provided data in the request body.
// @Tags jraOddsQuotes
// @Accept json
// @Produce json
// @Param data body types.CreateJraOddsQuotesRequest true "jraOddsQuotes information"
// @Success 200 {object} types.CreateJraOddsQuotesReply{}
// @Router /api/v1/jraOddsQuotes [post]
// @Security BearerAuth
func (h *jraOddsQuotesHandler) Create(c *gin.Context) {
	form := &types.CreateJraOddsQuotesRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraOddsQuotes := &model.JraOddsQuotes{}
	err = copier.Copy(jraOddsQuotes, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraOddsQuotes)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraOddsQuotes)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraOddsQuotes.ID})
}

// DeleteByID delete a jraOddsQuotes by id
// @Summary Delete a jraOddsQuotes by id
// @Description Deletes a existing jraOddsQuotes identified by the given id in the path.
// @Tags jraOddsQuotes
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraOddsQuotesByIDReply{}
// @Router /api/v1/jraOddsQuotes/{id} [delete]
// @Security BearerAuth
func (h *jraOddsQuotesHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraOddsQuotesIDFromPath(c)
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

// UpdateByID update a jraOddsQuotes by id
// @Summary Update a jraOddsQuotes by id
// @Description Updates the specified jraOddsQuotes by given id in the path, support partial update.
// @Tags jraOddsQuotes
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraOddsQuotesByIDRequest true "jraOddsQuotes information"
// @Success 200 {object} types.UpdateJraOddsQuotesByIDReply{}
// @Router /api/v1/jraOddsQuotes/{id} [put]
// @Security BearerAuth
func (h *jraOddsQuotesHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraOddsQuotesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraOddsQuotesByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraOddsQuotes := &model.JraOddsQuotes{}
	err = copier.Copy(jraOddsQuotes, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraOddsQuotes)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraOddsQuotes)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraOddsQuotes by id
// @Summary Get a jraOddsQuotes by id
// @Description Gets detailed information of a jraOddsQuotes specified by the given id in the path.
// @Tags jraOddsQuotes
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraOddsQuotesByIDReply{}
// @Router /api/v1/jraOddsQuotes/{id} [get]
// @Security BearerAuth
func (h *jraOddsQuotesHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraOddsQuotesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraOddsQuotes, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraOddsQuotesObjDetail{}
	err = copier.Copy(data, jraOddsQuotes)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraOddsQuotes)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraOddsQuotes": data})
}

// List get a paginated list of jraOddsQuotess by custom conditions
// @Summary Get a paginated list of jraOddsQuotess by custom conditions
// @Description Returns a paginated list of jraOddsQuotes based on query filters, including page number and size.
// @Tags jraOddsQuotes
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraOddsQuotessReply{}
// @Router /api/v1/jraOddsQuotes/list [post]
// @Security BearerAuth
func (h *jraOddsQuotesHandler) List(c *gin.Context) {
	form := &types.ListJraOddsQuotessRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraOddsQuotess, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraOddsQuotess(jraOddsQuotess)
	if err != nil {
		response.Error(c, ecode.ErrListJraOddsQuotes)
		return
	}

	response.Success(c, gin.H{
		"jraOddsQuotess": data,
		"total":        total,
	})
}

func getJraOddsQuotesIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraOddsQuotes(jraOddsQuotes *model.JraOddsQuotes) (*types.JraOddsQuotesObjDetail, error) {
	data := &types.JraOddsQuotesObjDetail{}
	err := copier.Copy(data, jraOddsQuotes)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraOddsQuotess(fromValues []*model.JraOddsQuotes) ([]*types.JraOddsQuotesObjDetail, error) {
	toValues := []*types.JraOddsQuotesObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraOddsQuotes(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
