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

var _ JraVenuesHandler = (*jraVenuesHandler)(nil)

// JraVenuesHandler defining the handler interface
type JraVenuesHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraVenuesHandler struct {
	iDao dao.JraVenuesDao
}

// NewJraVenuesHandler creating the handler interface
func NewJraVenuesHandler() JraVenuesHandler {
	return &jraVenuesHandler{
		iDao: dao.NewJraVenuesDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraVenuesCache(database.GetCacheType()),
		),
	}
}

// Create a new jraVenues
// @Summary Create a new jraVenues
// @Description Creates a new jraVenues entity using the provided data in the request body.
// @Tags jraVenues
// @Accept json
// @Produce json
// @Param data body types.CreateJraVenuesRequest true "jraVenues information"
// @Success 200 {object} types.CreateJraVenuesReply{}
// @Router /api/v1/jraVenues [post]
// @Security BearerAuth
func (h *jraVenuesHandler) Create(c *gin.Context) {
	form := &types.CreateJraVenuesRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraVenues := &model.JraVenues{}
	err = copier.Copy(jraVenues, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraVenues)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraVenues)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraVenues.ID})
}

// DeleteByID delete a jraVenues by id
// @Summary Delete a jraVenues by id
// @Description Deletes a existing jraVenues identified by the given id in the path.
// @Tags jraVenues
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraVenuesByIDReply{}
// @Router /api/v1/jraVenues/{id} [delete]
// @Security BearerAuth
func (h *jraVenuesHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraVenuesIDFromPath(c)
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

// UpdateByID update a jraVenues by id
// @Summary Update a jraVenues by id
// @Description Updates the specified jraVenues by given id in the path, support partial update.
// @Tags jraVenues
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraVenuesByIDRequest true "jraVenues information"
// @Success 200 {object} types.UpdateJraVenuesByIDReply{}
// @Router /api/v1/jraVenues/{id} [put]
// @Security BearerAuth
func (h *jraVenuesHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraVenuesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraVenuesByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraVenues := &model.JraVenues{}
	err = copier.Copy(jraVenues, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraVenues)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraVenues)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraVenues by id
// @Summary Get a jraVenues by id
// @Description Gets detailed information of a jraVenues specified by the given id in the path.
// @Tags jraVenues
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraVenuesByIDReply{}
// @Router /api/v1/jraVenues/{id} [get]
// @Security BearerAuth
func (h *jraVenuesHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraVenuesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraVenues, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraVenuesObjDetail{}
	err = copier.Copy(data, jraVenues)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraVenues)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraVenues": data})
}

// List get a paginated list of jraVenuess by custom conditions
// @Summary Get a paginated list of jraVenuess by custom conditions
// @Description Returns a paginated list of jraVenues based on query filters, including page number and size.
// @Tags jraVenues
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraVenuessReply{}
// @Router /api/v1/jraVenues/list [post]
// @Security BearerAuth
func (h *jraVenuesHandler) List(c *gin.Context) {
	form := &types.ListJraVenuessRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraVenuess, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraVenuess(jraVenuess)
	if err != nil {
		response.Error(c, ecode.ErrListJraVenues)
		return
	}

	response.Success(c, gin.H{
		"jraVenuess": data,
		"total":        total,
	})
}

func getJraVenuesIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraVenues(jraVenues *model.JraVenues) (*types.JraVenuesObjDetail, error) {
	data := &types.JraVenuesObjDetail{}
	err := copier.Copy(data, jraVenues)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraVenuess(fromValues []*model.JraVenues) ([]*types.JraVenuesObjDetail, error) {
	toValues := []*types.JraVenuesObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraVenues(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
