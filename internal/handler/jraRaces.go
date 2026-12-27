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

var _ JraRacesHandler = (*jraRacesHandler)(nil)

// JraRacesHandler defining the handler interface
type JraRacesHandler interface {
	Create(c *gin.Context)
	DeleteByID(c *gin.Context)
	UpdateByID(c *gin.Context)
	GetByID(c *gin.Context)
	List(c *gin.Context)
}

type jraRacesHandler struct {
	iDao dao.JraRacesDao
}

// NewJraRacesHandler creating the handler interface
func NewJraRacesHandler() JraRacesHandler {
	return &jraRacesHandler{
		iDao: dao.NewJraRacesDao(
			database.GetDB(), // db driver is mysql
			cache.NewJraRacesCache(database.GetCacheType()),
		),
	}
}

// Create a new jraRaces
// @Summary Create a new jraRaces
// @Description Creates a new jraRaces entity using the provided data in the request body.
// @Tags jraRaces
// @Accept json
// @Produce json
// @Param data body types.CreateJraRacesRequest true "jraRaces information"
// @Success 200 {object} types.CreateJraRacesReply{}
// @Router /api/v1/jraRaces [post]
// @Security BearerAuth
func (h *jraRacesHandler) Create(c *gin.Context) {
	form := &types.CreateJraRacesRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	jraRaces := &model.JraRaces{}
	err = copier.Copy(jraRaces, form)
	if err != nil {
		response.Error(c, ecode.ErrCreateJraRaces)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.Create(ctx, jraRaces)
	if err != nil {
		logger.Error("Create error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c, gin.H{"id": jraRaces.ID})
}

// DeleteByID delete a jraRaces by id
// @Summary Delete a jraRaces by id
// @Description Deletes a existing jraRaces identified by the given id in the path.
// @Tags jraRaces
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} types.DeleteJraRacesByIDReply{}
// @Router /api/v1/jraRaces/{id} [delete]
// @Security BearerAuth
func (h *jraRacesHandler) DeleteByID(c *gin.Context) {
	_, id, isAbort := getJraRacesIDFromPath(c)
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

// UpdateByID update a jraRaces by id
// @Summary Update a jraRaces by id
// @Description Updates the specified jraRaces by given id in the path, support partial update.
// @Tags jraRaces
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body types.UpdateJraRacesByIDRequest true "jraRaces information"
// @Success 200 {object} types.UpdateJraRacesByIDReply{}
// @Router /api/v1/jraRaces/{id} [put]
// @Security BearerAuth
func (h *jraRacesHandler) UpdateByID(c *gin.Context) {
	_, id, isAbort := getJraRacesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	form := &types.UpdateJraRacesByIDRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}
	form.ID = id

	jraRaces := &model.JraRaces{}
	err = copier.Copy(jraRaces, form)
	if err != nil {
		response.Error(c, ecode.ErrUpdateByIDJraRaces)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	ctx := middleware.WrapCtx(c)
	err = h.iDao.UpdateByID(ctx, jraRaces)
	if err != nil {
		logger.Error("UpdateByID error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	response.Success(c)
}

// GetByID get a jraRaces by id
// @Summary Get a jraRaces by id
// @Description Gets detailed information of a jraRaces specified by the given id in the path.
// @Tags jraRaces
// @Param id path string true "id"
// @Accept json
// @Produce json
// @Success 200 {object} types.GetJraRacesByIDReply{}
// @Router /api/v1/jraRaces/{id} [get]
// @Security BearerAuth
func (h *jraRacesHandler) GetByID(c *gin.Context) {
	_, id, isAbort := getJraRacesIDFromPath(c)
	if isAbort {
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRaces, err := h.iDao.GetByID(ctx, id)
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

	data := &types.JraRacesObjDetail{}
	err = copier.Copy(data, jraRaces)
	if err != nil {
		response.Error(c, ecode.ErrGetByIDJraRaces)
		return
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	response.Success(c, gin.H{"jraRaces": data})
}

// List get a paginated list of jraRacess by custom conditions
// @Summary Get a paginated list of jraRacess by custom conditions
// @Description Returns a paginated list of jraRaces based on query filters, including page number and size.
// @Tags jraRaces
// @Accept json
// @Produce json
// @Param data body types.Params true "query parameters"
// @Success 200 {object} types.ListJraRacessReply{}
// @Router /api/v1/jraRaces/list [post]
// @Security BearerAuth
func (h *jraRacesHandler) List(c *gin.Context) {
	form := &types.ListJraRacessRequest{}
	err := c.ShouldBindJSON(form)
	if err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InvalidParams)
		return
	}

	ctx := middleware.WrapCtx(c)
	jraRacess, total, err := h.iDao.GetByColumns(ctx, &form.Params)
	if err != nil {
		logger.Error("GetByColumns error", logger.Err(err), logger.Any("form", form), middleware.GCtxRequestIDField(c))
		response.Output(c, ecode.InternalServerError.ToHTTPCode())
		return
	}

	data, err := convertJraRacess(jraRacess)
	if err != nil {
		response.Error(c, ecode.ErrListJraRaces)
		return
	}

	response.Success(c, gin.H{
		"jraRacess": data,
		"total":        total,
	})
}

func getJraRacesIDFromPath(c *gin.Context) (string, uint64, bool) {
	idStr := c.Param("id")
	id, err := utils.StrToUint64E(idStr)
	if err != nil || id == 0 {
		logger.Warn("StrToUint64E error: ", logger.String("idStr", idStr), middleware.GCtxRequestIDField(c))
		return "", 0, true
	}

	return idStr, id, false
}

func convertJraRaces(jraRaces *model.JraRaces) (*types.JraRacesObjDetail, error) {
	data := &types.JraRacesObjDetail{}
	err := copier.Copy(data, jraRaces)
	if err != nil {
		return nil, err
	}
	// Note: if copier.Copy cannot assign a value to a field, add it here

	return data, nil
}

func convertJraRacess(fromValues []*model.JraRaces) ([]*types.JraRacesObjDetail, error) {
	toValues := []*types.JraRacesObjDetail{}
	for _, v := range fromValues {
		data, err := convertJraRaces(v)
		if err != nil {
			return nil, err
		}
		toValues = append(toValues, data)
	}

	return toValues, nil
}
