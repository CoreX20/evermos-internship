package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
)

func SaveUploadedFile(c *fiber.Ctx, formField string, uploadPath string) (string, error) {
	file, err := c.FormFile(formField)
	if err != nil {
		return "", fmt.Errorf("failed to get file: %w", err)
	}

	filename := fmt.Sprintf("%d-%s", time.Now().UnixNano(), file.Filename)
	savePath := filepath.Join(uploadPath, filename)
	
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	if err := c.SaveFile(file, savePath); err != nil {
        return "", fmt.Errorf("failed to save file: %w", err)
    }

	return filename, nil
}

func SaveUploadedFiles(ctx *fiber.Ctx, formField, uploadPath string) ([]string, error) {
    form, err := ctx.MultipartForm()
    if err != nil {
        return nil, fmt.Errorf("failed to parse multipart form: %w", err)
    }

    files := form.File[formField]
    if len(files) == 0 {
        return nil, fmt.Errorf("no files uploaded for field '%s'", formField)
    }

    if err := os.MkdirAll(uploadPath, 0755); err != nil {
        return nil, fmt.Errorf("failed to create upload directory: %w", err)
    }

    var savedFiles []string
    for _, file := range files {
        filename := fmt.Sprintf("%d-%s", time.Now().UnixNano(), file.Filename)
        savePath := filepath.Join(uploadPath, filename)

        if err := ctx.SaveFile(file, savePath); err != nil {
            return nil, fmt.Errorf("failed to save file '%s': %w", file.Filename, err)
        }

        savedFiles = append(savedFiles, filename)
    }

    return savedFiles, nil
}
