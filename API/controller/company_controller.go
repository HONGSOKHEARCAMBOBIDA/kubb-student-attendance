package controller

import (
	"context"
	"errors"
	"mysql/constant/apperror"
	"mysql/constant/share"
	"mysql/helper"
	"mysql/model"
	"mysql/pattern/res"
	"mysql/request"
	"mysql/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CompanyController struct {
	service service.CompanyService
}

func NewCompanyController() CompanyController {
	return CompanyController{
		service: service.NewCompanyService(),
	}
}

func (cr *CompanyController) CreateGeneration(c *gin.Context) {
	var input request.GenerationRequestCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.CreateGeneration(c, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company created")
}

func (cr *CompanyController) CreateShift(c *gin.Context) {
	var input request.ShiftRequestCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.CreateShift(c, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company created")
}

func (cr *CompanyController) UpdateGeneration(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	var input request.GenerationRequestUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateGeneration(c, id, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company Updated")
}

func (cr *CompanyController) UpdateShift(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	var input request.ShiftRequestUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateShift(c, id, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company Updat")
}

func (cr *CompanyController) ToggleGeneration(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.ToggleGeneration(c, id); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "status company changed")
}

func (cr *CompanyController) GetClassNoPagination(c *gin.Context) {
	data, err := cr.service.GetClassNoPagination(c)
	if err != nil {
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) GetMajor(c *gin.Context) {
	data, err := cr.service.GetMajor(c)
	if err != nil {
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) GetShift(c *gin.Context) {
	data, err := cr.service.GetShift(c)
	if err != nil {
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) GetGeneration(c *gin.Context) {
	data, err := cr.service.GetGeneration(c)
	if err != nil {
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) GetProgramme(c *gin.Context) {
	data, err := cr.service.GetProgramme(c)
	if err != nil {
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) GetFaculty(c *gin.Context) {
	data, err := cr.service.GetFaculty(c)
	if err != nil {
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) SaveFaculty(c *gin.Context) {
	var input model.Faculty
	if err := c.ShouldBindJSON(&input); err != nil {
		res.Fail(c, 400, "BAD_REQUEST", err.Error())
		return
	}
	if err := cr.service.SaveFaculty(c, &input); err != nil {
		res.Fail(c, 168, "CAN NOT SAVE", err.Error())
	}
	res.OK(c, 200)
}

func (cr CompanyController) GetClass(c *gin.Context) {
	page, pageSize := helper.GetPagination(c)
	userID, ok := helper.GetUserID(c)
	if !ok {
		return
	}
	filter := map[string]string{
		"name":          c.Query("name"),
		"major_id":      c.Query("major_id"),
		"shift_id":      c.Query("shift_id"),
		"generation_id": c.Query("generation_id"),
		"programme_id":  c.Query("programme_id"),
		"controlled_by": c.Query("controlled_by"),
		"year":          c.Query("year"),
		"semester":      c.Query("semester"),
	}

	data, meta, err := cr.service.GetClass(userID, c.Request.Context(), request.Pagination{
		Page:     page,
		PageSize: pageSize,
	}, filter)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			share.ResponseError(c, http.StatusGatewayTimeout, err.Error())
			return
		}
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponsePagination(c, 200, data, meta)
}

func (cr *CompanyController) GetClassScan(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		share.ResponseError(c, http.StatusUnauthorized, "please login")
		return
	}
	data, err := cr.service.GetClassScan(c, userID)
	if err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr CompanyController) CreateClass(c *gin.Context) {
	var input request.ClassRequestCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.CreateClass(c, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company created")
}

func (cr CompanyController) UpdateClass(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	var input request.ClassRequestUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateClass(c, id, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company Updated")
}

func (cr CompanyController) ChangeStatusClass(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.ChangeStatusClass(c, id); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "status company changed")
}

func (cr *CompanyController) UpdateTelegram(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	var input request.CompanyRequestUpdateTelegram
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateTelegram(c, id, input); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "company telegram updated")
}

func (cr *CompanyController) ShowManageCompany(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		share.ResponseError(c, http.StatusUnauthorized, "please login")
		return
	}
	data, err := cr.service.ShowManageCompany(c, userID)
	if err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) UpdateExamFinal(c *gin.Context) {
	idparam := c.Param("id")
	id, err := strconv.Atoi(idparam)
	if err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateExamFinal(c, id); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "status company changed")
}

func (cr *CompanyController) CreateExamPlatform(c *gin.Context) {
	userID, ok := helper.GetUserID(c)
	if !ok {
		return
	}
	var input request.ExamPlatform
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.CreateExamPlatform(c.Request.Context(), input, userID); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "exam created")
}

func (cr *CompanyController) ListExamPlatforms(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	data, err := cr.service.ListExamPlatforms(c, id)
	if err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) UpdateExamPlatform(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	userID, ok := helper.GetUserID(c)
	if !ok {
		return
	}
	var input request.ExamPlatformRequestUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateExamPlatform(c, id, input, userID); err != nil {
		share.ResponseError(
			c,
			apperror.HTTPStatus(err),
			apperror.ClientMessage(err),
		)
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (cr *CompanyController) DeleteExamPlatform(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	if err := cr.service.DeleteExamPlatform(c, id); err != nil {
		share.ResponseError(c, apperror.HTTPStatus(err), apperror.ClientMessage(err))
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "Deleted")
}

func (cr *CompanyController) UpdateExamPlatformDetail(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	var input request.ExamPlatformDetail
	if err := c.ShouldBindJSON(&input); err != nil {
		share.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := cr.service.UpdateExamPlatformDetail(c, id, input); err != nil {
		share.ResponseError(
			c,
			apperror.HTTPStatus(err),
			apperror.ClientMessage(err),
		)
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (cr *CompanyController) CreateClassDetail(c *gin.Context) {
	var input []request.ClassDetail
	if err := c.ShouldBindJSON(&input); err != nil {
		res.Fail(c, 400, "BAD_REQUEST", err.Error())
		return
	}
	if err := cr.service.CreateClassDetail(c, input); err != nil {
		res.Fail(c, 400, "CAN NOT CREATE", err.Error())
		return
	}
	res.OK(c, 200)
}

func (cr *CompanyController) GetClassDetail(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	data, err := cr.service.GetClassDetail(c, id)
	if err != nil {
		res.Fail(c, http.StatusNotFound, "NOT FOUND", err.Error())
		return
	}
	share.RespondDate(c, http.StatusOK, data)
}

func (cr *CompanyController) UpdateClassDetail(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	var input request.ClassDetail
	if err := c.ShouldBindJSON(&input); err != nil {
		res.Fail(c, 400, "BAD_REQUEST", err.Error())
		return
	}
	if err := cr.service.UpdateClassDetail(c, id, input); err != nil {
		res.Fail(c, 400, "CAN NOT UPDATE", err.Error())
		return
	}
	res.OK(c, 200)
}

func (cr *CompanyController) InsertUserClass(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	var studentIDs []int
	if err := c.ShouldBindJSON(&studentIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := cr.service.InsertUserClass(c.Request.Context(), id, studentIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "Created")
}

func (cr *CompanyController) GetAdmission(c *gin.Context) {
	filter := map[string]string{
		"name":          c.Query("name"),
		"major_id":      c.Query("major_id"),
		"shift_id":      c.Query("shift_id"),
		"generation_id": c.Query("generation_id"),
		"programme_id":  c.Query("programme_id"),
		"year":          c.Query("year"),
	}
	data, err := cr.service.GetAdmission(c, filter)
	if err != nil {
		share.ResponseError(c, http.StatusNotFound, err.Error())
		return
	}
	share.RespondDate(c, 200, data)
}

func (cr *CompanyController) RemoveUserClass(c *gin.Context) {
	id, ok := helper.GetParamID(c)
	if !ok {
		return
	}
	if err := cr.service.RemoveUserClass(c, id); err != nil {
		share.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.ResponseSuccess(c, http.StatusOK, "Deleted")
}
