// package db

// import (
// 	"os"
// 	"path/filepath"

// 	"gorm.io/driver/sqlite"
// 	"gorm.io/gorm"
// )

// var DB *gorm.DB

// func Init() error {
// 	configDir, err := os.UserConfigDir()
// 	if err != nil {
// 		return err
// 	}

// 	dir := filepath.Join(configDir, "om")

// 	if err := os.MkdirAll(dir, 0755); err != nil {
// 		return err
// 	}

// 	path := filepath.Join(dir, "om.db")

// 	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
// 	if err != nil {
// 		return err
// 	}

// 	DB = db

// 	return DB.AutoMigrate(&Setting{})
// }
