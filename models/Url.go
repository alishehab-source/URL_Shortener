package models

import "gorm.io/gorm"

//DB
type URL struct{
	gorm.Model
	LongURL string   `json:"Long-url" gorm:"not null"`
	ShortCode string `json:"short-code" gorm:"unique;not null;index"`
}



