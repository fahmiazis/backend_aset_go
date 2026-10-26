package models

import "time"

// AppRelease — satu rilis APK aplikasi mobile. Versi terbaru = BuildNumber
// terbesar; app membandingkannya dengan versionCode yang terpasang.
type AppRelease struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	VersionName  string    `gorm:"size:50;not null" json:"version_name"`
	BuildNumber  uint      `gorm:"not null;uniqueIndex" json:"build_number"`
	ReleaseNotes *string   `gorm:"type:text" json:"release_notes"`
	FileName     string    `gorm:"size:255;not null" json:"file_name"`
	FilePath     string    `gorm:"size:500;not null" json:"-"`
	FileSize     int64     `gorm:"not null;default:0" json:"file_size"`
	CreatedBy    *string   `gorm:"size:100" json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (AppRelease) TableName() string { return "app_releases" }
