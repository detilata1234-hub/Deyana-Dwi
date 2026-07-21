package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main/ai"
)

type RequestAI struct {
	Pertanyaan string `json:"pertanyaan"`
}

func ChatAI(c *gin.Context) {

	var req RequestAI

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"pesan": "Request tidak valid",
		})
		return
	}

	jawaban := ai.TanyaAi("api-user", req.Pertanyaan)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"jawaban": jawaban,
	})
}