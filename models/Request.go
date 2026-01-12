package models

//API - Client
type ShortenRequest struct{
	URL string `json:"url"`
}

//Server
type ShortenResponse struct{
	ShortURL string	 `json:"short-url"`
	LongURL string	 `json:"long-url"`
	ShortCode string `json:"short-code"`
}