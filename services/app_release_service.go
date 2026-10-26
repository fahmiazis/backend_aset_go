package services

import (
	"backend-go/config"
	"backend-go/dto"
	"backend-go/models"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ============================================================================
// RELEASE APK — upload APK dari web, app mobile mengecek versi terbaru
// ============================================================================

// MaxAppReleaseSize — batas ukuran APK
const MaxAppReleaseSize = 200 << 20 // 200 MB

func appReleaseResponse(r models.AppRelease, names map[string]string) dto.AppReleaseResponse {
	res := dto.AppReleaseResponse{
		ID:           r.ID,
		VersionName:  r.VersionName,
		BuildNumber:  r.BuildNumber,
		ReleaseNotes: r.ReleaseNotes,
		FileName:     r.FileName,
		FileSize:     r.FileSize,
		DownloadPath: fmt.Sprintf("/app-releases/%d/download", r.ID),
		CreatedBy:    r.CreatedBy,
		CreatedAt:    r.CreatedAt,
	}
	if r.CreatedBy != nil {
		if name, ok := names[*r.CreatedBy]; ok {
			res.CreatedByName = &name
		}
	}
	return res
}

// GetAppReleases — semua rilis, terbaru dulu
func GetAppReleases() ([]dto.AppReleaseResponse, error) {
	var rows []models.AppRelease
	if err := config.DB.Order("build_number DESC").Find(&rows).Error; err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.CreatedBy != nil {
			ids = append(ids, *r.CreatedBy)
		}
	}
	names := resolveUserFullnames(ids)

	res := make([]dto.AppReleaseResponse, 0, len(rows))
	for _, r := range rows {
		res = append(res, appReleaseResponse(r, names))
	}
	return res, nil
}

// GetLatestAppRelease — rilis dengan build_number terbesar; nil kalau belum ada
func GetLatestAppRelease() (*dto.AppReleaseResponse, error) {
	var r models.AppRelease
	if err := config.DB.Order("build_number DESC").First(&r).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	res := appReleaseResponse(r, nil)
	return &res, nil
}

// AppReleaseFile — path file APK & nama unduhannya
func AppReleaseFile(id uint) (path, name string, err error) {
	var r models.AppRelease
	if err := config.DB.First(&r, id).Error; err != nil {
		return "", "", errors.New("release not found")
	}
	if _, err := os.Stat(r.FilePath); err != nil {
		return "", "", errors.New("release file not found on server")
	}
	return r.FilePath, r.FileName, nil
}

// CreateAppRelease menyimpan APK lalu mencatat rilisnya. build_number harus
// lebih besar dari rilis yang sudah ada, supaya app yang sudah update tidak
// disuruh "update" ke versi yang lebih lama.
func CreateAppRelease(userID string, req dto.CreateAppReleaseRequest, file *multipart.FileHeader) (*dto.AppReleaseResponse, error) {
	if file.Size > MaxAppReleaseSize {
		return nil, fmt.Errorf("file too large (max %d MB)", MaxAppReleaseSize>>20)
	}
	if !strings.EqualFold(filepath.Ext(file.Filename), ".apk") {
		return nil, errors.New("only .apk files are allowed")
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// APK = arsip ZIP, cek magic number-nya
	head := make([]byte, 4)
	if _, err := io.ReadFull(src, head); err != nil || string(head) != "PK\x03\x04" {
		return nil, errors.New("file is not a valid APK")
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	var latest models.AppRelease
	if err := config.DB.Order("build_number DESC").First(&latest).Error; err == nil {
		if req.BuildNumber <= latest.BuildNumber {
			return nil, fmt.Errorf("build number must be greater than the latest release (%d)", latest.BuildNumber)
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	dir := filepath.Join(AttachmentStorageRoot(), "app-releases")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create release directory: %w", err)
	}

	versionName := strings.TrimSpace(req.VersionName)
	path := filepath.Join(dir, fmt.Sprintf("build%d_%d.apk", req.BuildNumber, time.Now().UnixNano()))
	dst, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	size, err := io.Copy(dst, src)
	dst.Close()
	if err != nil {
		os.Remove(path)
		return nil, err
	}

	release := models.AppRelease{
		VersionName: versionName,
		BuildNumber: req.BuildNumber,
		FileName:    fmt.Sprintf("ams-%s+%d.apk", versionName, req.BuildNumber),
		FilePath:    path,
		FileSize:    size,
	}
	if notes := strings.TrimSpace(req.ReleaseNotes); notes != "" {
		release.ReleaseNotes = &notes
	}
	if userID != "" {
		release.CreatedBy = &userID
	}
	if err := config.DB.Create(&release).Error; err != nil {
		os.Remove(path)
		return nil, err
	}

	res := appReleaseResponse(release, nil)
	res.CreatedByName = resolveUserFullname(userID)
	return &res, nil
}

// DeleteAppRelease menghapus rilis beserta file APK-nya
func DeleteAppRelease(id uint) error {
	var r models.AppRelease
	if err := config.DB.First(&r, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("release not found")
		}
		return err
	}
	if err := config.DB.Delete(&r).Error; err != nil {
		return err
	}
	os.Remove(r.FilePath)
	return nil
}
