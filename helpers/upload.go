package helpers

import (
	"commerce/structs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UploadFile(c *gin.Context, config *structs.UploadConfig) structs.UploadResult {
	if config.File == nil {
		return structs.UploadResult{
			Response: &structs.ErrorResponse{
				Success: false,
				Message: "File is required",
				Errors:  map[string]string{"file": "No file was uploaded"},
			},
		}
	}

	if config.File.Size > config.MaxSize {
		return structs.UploadResult{
			Response: &structs.ErrorResponse{
				Success: false,
				Message: "File size too big",
				Errors:  map[string]string{"file": "File size too big"},
			},
		}
	}

	ext := strings.ToLower(filepath.Ext(config.File.Filename))
	allowed := false
	for _, t := range config.AllowedTypes {
		if ext == t {
			allowed = true
			break
		}
	}

	if !allowed {
		return structs.UploadResult{
			Response: &structs.ErrorResponse{
				Success: false,
				Message: "Allowed file type not allowed",
				Errors:  map[string]string{"file": "File type not allowed"},
			},
		}
	}

	uuidName := uuid.New().String()
	fileName := uuidName + ext
	filePath := filepath.Join(config.DestinationDir, fileName)

	if err := os.MkdirAll(config.DestinationDir, 0755); err != nil {
		return structs.UploadResult{
			Response: &structs.ErrorResponse{
				Success: false,
				Message: "Error creating destination directory",
				Errors:  map[string]string{"file": "Error creating destination directory"},
			},
		}
	}

	if err := c.SaveUploadedFile(config.File, filePath); err != nil {
		return structs.UploadResult{
			Response: &structs.ErrorResponse{
				Success: false,
				Message: "Error saving file",
				Errors:  map[string]string{"file": "Error saving file"},
			},
		}
	}

	return structs.UploadResult{
		FileName: fileName,
		FilePath: filePath,
	}
}

func RemoveFile(filePath string) error {
	return os.Remove(filePath)
}
