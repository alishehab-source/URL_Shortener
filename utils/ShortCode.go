package utils

import (
	"math/rand"
	"net/url"
	"strings"
	"time"
)

func GenerateShortCode(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	rand.Seed(time.Now().UnixNano())
	result := make([]byte, length)

	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}

	return string(result)
}

func IsValidURL(str string) bool {
	if str == "" {
		return false
	}

	u, err := url.Parse(str)
	if err != nil {
		return false
	}

	return u.Scheme != "" && u.Host != ""
}

func NormalizeURL(str string) string {
	if !strings.HasPrefix(str, "http://") && !strings.HasPrefix(str, "https://") {
		return "https://" + str
	}
	return str
}