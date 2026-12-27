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

var _ JraWin5RoundsHandler = (*jraWin5RoundsHandler)(nil)

// JraWin5RoundsHandler defining the handler interface
type JraWin5RoundsHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraWin5RoundsHandler struct {
	iDao dao.JraWin5RoundsDao
}

// NewJraWin5RoundsHandler creating the handler interface
func NewJraWin5RoundsHandler() JraWin5RoundsHandler {
	return &jraWin5RoundsHandler{
		iDao: dao.NewJraWin5RoundsDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraWin5RoundsCache(database.GetCacheType()),
		),
	}
}

// Create a new jraWin5Rounds
// @Summary Create a new jraWin5Rounds
// @Description Creates a new jraWin5Rounds entity using the provided data in the request body.
// @Tags jraWin5Rounds
// @Accept json
// @Produce json
// @Param data body types.CreateJraWin5RoundsRequest true "jraWin5Rounds information"
// @Success 200 {object} types.CreateJraWin5RoundsReply{}
// @Router /api/v1/jraWin5Rounds [post]
// @Security BearerAuth
func (h *jraWin5RoundsHandler) Create(c *gin.Context) {
	form := &types.CreateJraWin5RoundsRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraWin5Rounds := &model.JraWin5Rounds{}
	err = copier.Copy(jraWin5Rounds, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraWin5Rounds)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraWin5Rounds)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraWin5Rounds.ID})
}

// DeleteByID delete a jraWin5Rounds by id
// @Summary Delete a jraWin5Rounds by id
// @Description Deletes a existing jraWin5Rounds identified by the given id in the path.
// @Tags jraWin5Rounds
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraWin5RoundsByIDReply{}
// @Router /api/v1/jraWin5Rounds/{id} [delete]
// @Security BearerAuth
func (h *jraWin5RoundsHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraWin5RoundsIDFromPath(c)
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

// UpdateByID update a jraWin5Rounds by id
// @Summary Update a jraWin5Rounds by id
// @Description Updates the specified jraWin5Rounds by given id in the path, support partial update.
// @Tags jraWin5Rounds
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraWin5RoundsByIDRequest true "jraWin5Rounds information"
// @Success 200 {object} types.UpdateJraWin5RoundsByIDReply{}
// @Router /api/v1/jraWin5Rounds/{id} [put]
// @Security BearerAuth
func (h *jraWin5RoundsHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraWin5RoundsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraWin5RoundsByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraWin5Rounds := &model.JraWin5Rounds{}
	err = copier.Copy(jraWin5Rounds, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraWin5Rounds)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraWin5Rounds)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraWin5Rounds by id
// @Summary Get a jraWin5Rounds by id
// @Description Gets detailed information of a jraWin5Rounds specified by the given id in the path.
// @Tags jraWin5Rounds
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraWin5RoundsByIDReply{}
// @Router /api/v1/jraWin5Rounds/{id} [get]
// @Security BearerAuth
func (h *jraWin5RoundsHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraWin5RoundsIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraWin5Rounds, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraWin5RoundsObjDetail{}
	err = copier.Copy(data, jraWin5Rounds)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraWin5Rounds)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraWin5Rounds": data})
}

// List get a paginated list of jraWin5Roundss by custom conditions
// @Summary Get a paginated list of jraWin5Roundss by custom conditions
// @Description Returns a paginated list of jraWin5Rounds based on query filters, including page number and size.
// @Tags jraWin5Rounds
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraWin5RoundssReply{}
// @Router /api/v1/jraWin5Rounds/list [post]
// @Security BearerAuth
func (h *jraWin5RoundsHandler) List(c *gin.Context) {
	form := &types.ListJraWin5RoundssRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraWin5Roundss, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraWin5Roundss(jraWin5Roundss)
	if err != nil {
		response.Error(c, ecode.ErrListJraWin5Rounds)
		return
	}

	response.Success(c, gin.H{
		"jraWin5Roundss": data,
		"total":        total,
	})
}

func getJraWin5RoundsIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraWin5Rounds(jraWin5Rounds *model.JraWin5Rounds) (*types.JraWin5RoundsObjDetail, error) {
	data := &types.JraWin5RoundsObjDetail{}
	err := copier.Copy(data, jraWin5Rounds)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraWin5Roundss(fromValues []*model.JraWin5Rounds) ([]*types.JraWin5RoundsObjDetail, error) {
	toValues := []*types.JraWin5RoundsObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraWin5Rounds(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
