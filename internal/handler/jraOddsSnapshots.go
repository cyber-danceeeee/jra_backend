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

var _ JraOddsSnapshotsHandler = (*jraOddsSnapshotsHandler)(nil)

// JraOddsSnapshotsHandler defining the handler interface
type JraOddsSnapshotsHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraOddsSnapshotsHandler struct {
	iDao dao.JraOddsSnapshotsDao
}

// NewJraOddsSnapshotsHandler creating the handler interface
func NewJraOddsSnapshotsHandler() JraOddsSnapshotsHandler {
	return &jraOddsSnapshotsHandler{
		iDao: dao.NewJraOddsSnapshotsDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraOddsSnapshotsCache(database.GetCacheType()),
		),
	}
}

// Create a new jraOddsSnapshots
// @Summary Create a new jraOddsSnapshots
// @Description Creates a new jraOddsSnapshots entity using the provided data in the request body.
// @Tags jraOddsSnapshots
// @Accept json
// @Produce json
// @Param data body types.CreateJraOddsSnapshotsRequest true "jraOddsSnapshots information"
// @Success 200 {object} types.CreateJraOddsSnapshotsReply{}
// @Router /api/v1/jraOddsSnapshots [post]
// @Security BearerAuth
func (h *jraOddsSnapshotsHandler) Create(c *gin.Context) {
	form := &types.CreateJraOddsSnapshotsRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraOddsSnapshots := &model.JraOddsSnapshots{}
	err = copier.Copy(jraOddsSnapshots, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraOddsSnapshots)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraOddsSnapshots)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraOddsSnapshots.ID})
}

// DeleteByID delete a jraOddsSnapshots by id
// @Summary Delete a jraOddsSnapshots by id
// @Description Deletes a existing jraOddsSnapshots identified by the given id in the path.
// @Tags jraOddsSnapshots
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraOddsSnapshotsByIDReply{}
// @Router /api/v1/jraOddsSnapshots/{id} [delete]
// @Security BearerAuth
func (h *jraOddsSnapshotsHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraOddsSnapshotsIDFromPath(c)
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

// UpdateByID update a jraOddsSnapshots by id
// @Summary Update a jraOddsSnapshots by id
// @Description Updates the specified jraOddsSnapshots by given id in the path, support partial update.
// @Tags jraOddsSnapshots
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraOddsSnapshotsByIDRequest true "jraOddsSnapshots information"
// @Success 200 {object} types.UpdateJraOddsSnapshotsByIDReply{}
// @Router /api/v1/jraOddsSnapshots/{id} [put]
// @Security BearerAuth
func (h *jraOddsSnapshotsHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraOddsSnapshotsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraOddsSnapshotsByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraOddsSnapshots := &model.JraOddsSnapshots{}
	err = copier.Copy(jraOddsSnapshots, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraOddsSnapshots)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraOddsSnapshots)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraOddsSnapshots by id
// @Summary Get a jraOddsSnapshots by id
// @Description Gets detailed information of a jraOddsSnapshots specified by the given id in the path.
// @Tags jraOddsSnapshots
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraOddsSnapshotsByIDReply{}
// @Router /api/v1/jraOddsSnapshots/{id} [get]
// @Security BearerAuth
func (h *jraOddsSnapshotsHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraOddsSnapshotsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraOddsSnapshots, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraOddsSnapshotsObjDetail{}
	err = copier.Copy(data, jraOddsSnapshots)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraOddsSnapshots)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraOddsSnapshots": data})
}

// List get a paginated list of jraOddsSnapshotss by custom conditions
// @Summary Get a paginated list of jraOddsSnapshotss by custom conditions
// @Description Returns a paginated list of jraOddsSnapshots based on query filters, including page number and size.
// @Tags jraOddsSnapshots
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraOddsSnapshotssReply{}
// @Router /api/v1/jraOddsSnapshots/list [post]
// @Security BearerAuth
func (h *jraOddsSnapshotsHandler) List(c *gin.Context) {
	form := &types.ListJraOddsSnapshotssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraOddsSnapshotss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraOddsSnapshotss(jraOddsSnapshotss)
	if err != nil {
		response.Error(c, ecode.ErrListJraOddsSnapshots)
		return
	}

	response.Success(c, gin.H{
		"jraOddsSnapshotss": data,
		"total":        total,
	})
}

func getJraOddsSnapshotsIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraOddsSnapshots(jraOddsSnapshots *model.JraOddsSnapshots) (*types.JraOddsSnapshotsObjDetail, error) {
	data := &types.JraOddsSnapshotsObjDetail{}
	err := copier.Copy(data, jraOddsSnapshots)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraOddsSnapshotss(fromValues []*model.JraOddsSnapshots) ([]*types.JraOddsSnapshotsObjDetail, error) {
	toValues := []*types.JraOddsSnapshotsObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraOddsSnapshots(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
