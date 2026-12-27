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

var _ JraRunnersHandler = (*jraRunnersHandler)(nil)

// JraRunnersHandler defining the handler interface
type JraRunnersHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraRunnersHandler struct {
	iDao dao.JraRunnersDao
}

// NewJraRunnersHandler creating the handler interface
func NewJraRunnersHandler() JraRunnersHandler {
	return &jraRunnersHandler{
		iDao: dao.NewJraRunnersDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraRunnersCache(database.GetCacheType()),
		),
	}
}

// Create a new jraRunners
// @Summary Create a new jraRunners
// @Description Creates a new jraRunners entity using the provided data in the request body.
// @Tags jraRunners
// @Accept json
// @Produce json
// @Param data body types.CreateJraRunnersRequest true "jraRunners information"
// @Success 200 {object} types.CreateJraRunnersReply{}
// @Router /api/v1/jraRunners [post]
// @Security BearerAuth
func (h *jraRunnersHandler) Create(c *gin.Context) {
	form := &types.CreateJraRunnersRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraRunners := &model.JraRunners{}
	err = copier.Copy(jraRunners, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraRunners)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraRunners)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraRunners.ID})
}

// DeleteByID delete a jraRunners by id
// @Summary Delete a jraRunners by id
// @Description Deletes a existing jraRunners identified by the given id in the path.
// @Tags jraRunners
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraRunnersByIDReply{}
// @Router /api/v1/jraRunners/{id} [delete]
// @Security BearerAuth
func (h *jraRunnersHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraRunnersIDFromPath(c)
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

// UpdateByID update a jraRunners by id
// @Summary Update a jraRunners by id
// @Description Updates the specified jraRunners by given id in the path, support partial update.
// @Tags jraRunners
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraRunnersByIDRequest true "jraRunners information"
// @Success 200 {object} types.UpdateJraRunnersByIDReply{}
// @Router /api/v1/jraRunners/{id} [put]
// @Security BearerAuth
func (h *jraRunnersHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraRunnersIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraRunnersByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraRunners := &model.JraRunners{}
	err = copier.Copy(jraRunners, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraRunners)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraRunners)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraRunners by id
// @Summary Get a jraRunners by id
// @Description Gets detailed information of a jraRunners specified by the given id in the path.
// @Tags jraRunners
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraRunnersByIDReply{}
// @Router /api/v1/jraRunners/{id} [get]
// @Security BearerAuth
func (h *jraRunnersHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraRunnersIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRunners, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraRunnersObjDetail{}
	err = copier.Copy(data, jraRunners)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraRunners)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraRunners": data})
}

// List get a paginated list of jraRunnerss by custom conditions
// @Summary Get a paginated list of jraRunnerss by custom conditions
// @Description Returns a paginated list of jraRunners based on query filters, including page number and size.
// @Tags jraRunners
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraRunnerssReply{}
// @Router /api/v1/jraRunners/list [post]
// @Security BearerAuth
func (h *jraRunnersHandler) List(c *gin.Context) {
	form := &types.ListJraRunnerssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRunnerss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraRunnerss(jraRunnerss)
	if err != nil {
		response.Error(c, ecode.ErrListJraRunners)
		return
	}

	response.Success(c, gin.H{
		"jraRunnerss": data,
		"total":        total,
	})
}

func getJraRunnersIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraRunners(jraRunners *model.JraRunners) (*types.JraRunnersObjDetail, error) {
	data := &types.JraRunnersObjDetail{}
	err := copier.Copy(data, jraRunners)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraRunnerss(fromValues []*model.JraRunners) ([]*types.JraRunnersObjDetail, error) {
	toValues := []*types.JraRunnersObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraRunners(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
