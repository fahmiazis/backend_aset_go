package dto

import "time"

// ============================================================
// APP RELEASE DTOs
// ============================================================

// CreateAppReleaseRequest — field form multipart; file APK di field "file".
type CreateAppReleaseRequest struct {
	VersionName  string `form:"version_name" binding:"required,max=50"`
	BuildNumber  uint   `form:"build_number" binding:"required,min=1"`
	ReleaseNotes string `form:"release_notes"`
}

type AppReleaseResponse struct {
	ID            uint      `json:"id"`
	VersionName   string    `json:"version_name"`
	BuildNumber   uint      `json:"build_number"`
	ReleaseNotes  *string   `json:"release_notes"`
	FileName      string    `json:"file_name"`
	FileSize      int64     `json:"file_size"`
	DownloadPath  string    `json:"download_path"` // relatif terhadap /api/v1
	CreatedBy     *string   `json:"created_by"`
	CreatedByName *string   `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}
