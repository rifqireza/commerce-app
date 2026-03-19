package structs

import "mime/multipart"

type SliderCreateRequest struct {
	Link  string               `json:"link"`
	Image multipart.FileHeader `json:"image" binding:"required"`
}

type SliderResponse struct {
	Id    string `json:"id"`
	Image string `json:"image"`
	Link  string `json:"link"`
}
