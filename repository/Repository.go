package repository

import (
	
	"url-shortener/database"
	"url-shortener/models"
)

//save
func SaveURL(url *models.URL)error{
	return database.DB.Create(url).Error
}
//Get By URL By Short Code
func GetURLByCode (shortCode string)(*models.URL, error){
	var url models.URL
	err:= database.DB.Where("short-code = ?",shortCode).First(&url).Error
	if err!=nil{
		return nil,err
	}
	return &url,nil
}
//Check For Code
func CodeExists(shortCode string)bool{
	var count int64
	database.DB.Model(&models.URL{}).Where("short-code = ?",shortCode).Count(&count)
	return count>0
}
