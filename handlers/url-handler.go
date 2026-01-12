package handlers

import (
	"url-shortener/models"
	"url-shortener/repository"
	"url-shortener/utils"

	"github.com/gofiber/fiber/v2"
)

// تقصير URL
func ShortenURL(c *fiber.Ctx) error {
	var req models.ShortenRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "بيانات غير صحيحة",
		})
	}

	if req.URL == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "الرابط مطلوب",
		})
	}

	normalizedURL := utils.NormalizeURL(req.URL)

	if !utils.IsValidURL(normalizedURL) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "رابط غير صحيح",
		})
	}

	var shortCode string
	maxAttempts := 10

	for i := 0; i < maxAttempts; i++ {
		shortCode = utils.GenerateShortCode(6)
		if !repository.CodeExists(shortCode) {
			break
		}
	}

	url := &models.URL{
		LongURL:   normalizedURL,
		ShortCode: shortCode,
	}

	if err := repository.SaveURL(url); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "فشل حفظ الرابط",
		})
	}

	baseURL := c.BaseURL()
	shortURL := baseURL + "/" + shortCode

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "تم إنشاء الرابط المختصر",
		"data": models.ShortenResponse{
			ShortURL:  shortURL,
			LongURL:   normalizedURL,
			ShortCode: shortCode,
		},
	})
}

//  لرابط الأصلي
func RedirectURL(c *fiber.Ctx) error {
	shortCode := c.Params("code")

	url, err := repository.GetURLByCode(shortCode)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "الرابط غير موجود",
		})
	}

	return c.Redirect(url.LongURL, fiber.StatusMovedPermanently)
}