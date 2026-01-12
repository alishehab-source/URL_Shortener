package database

import (
	"fmt"
	"log"

	"url-shortener/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() error {
	var err error

	DB, err = gorm.Open(sqlite.Open("urls.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("فشل الاتصال بقاعدة البيانات: %w", err)
	}

	log.Println("تم الاتصال بقاعدة البيانات ")

	if err := DB.AutoMigrate(&models.URL{}); err != nil {
		return fmt.Errorf("فشل إنشاء الجداول: %w", err)
	}

	log.Println("تم إنشاء الجداول ")
	return nil
}
