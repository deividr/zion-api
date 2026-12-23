package controller

import (
	"net/http"

	"github.com/deividr/zion-api/internal/application/use-cases/upload"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/gin-gonic/gin"
)

type UploadController struct {
	uploadUseCase *upload.UploadUseCase
	logger        *logger.Logger
}

func NewUploadController(uploadUseCase *upload.UploadUseCase) *UploadController {
	return &UploadController{
		uploadUseCase: uploadUseCase,
		logger:        logger.New(),
	}
}

func (c *UploadController) GetPresignedURL(ctx *gin.Context) {
	response, err := c.uploadUseCase.Execute(ctx.Request.Context())
	if err != nil {
		c.logger.Error("Error generating presigned URL", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate upload URL"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"signedUrl": response.SignedURL,
		"publicUrl": response.PublicURL,
	})
}
