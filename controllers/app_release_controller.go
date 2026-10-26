package controllers

import (
	"backend-go/dto"
	"backend-go/services"
	"backend-go/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetAppReleases - GET /app-releases
func GetAppReleases(c *gin.Context) {
	rows, err := services.GetAppReleases()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "App releases retrieved successfully", rows)
}

// GetLatestAppRelease - GET /app-releases/latest — data null kalau belum ada rilis
func GetLatestAppRelease(c *gin.Context) {
	release, err := services.GetLatestAppRelease()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Latest app release retrieved successfully", release)
}

// DownloadAppRelease - GET /app-releases/:id/download — tanpa auth, karena
// dibuka di browser HP yang tidak membawa token
func DownloadAppRelease(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid id")
		return
	}

	path, name, err := services.AppReleaseFile(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}
	c.Header("Content-Type", "application/vnd.android.package-archive")
	c.FileAttachment(path, name)
}

// CreateAppRelease - POST /app-releases (multipart: file, version_name,
// build_number, release_notes)
func CreateAppRelease(c *gin.Context) {
	var req dto.CreateAppReleaseRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "file is required")
		return
	}

	release, err := services.CreateAppRelease(c.GetString("user_id"), req, file)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, "App release uploaded successfully", release)
}

// DeleteAppRelease - DELETE /app-releases/:id
func DeleteAppRelease(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid id")
		return
	}

	if err := services.DeleteAppRelease(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "App release deleted successfully", nil)
}
