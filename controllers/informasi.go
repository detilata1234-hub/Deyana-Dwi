package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main/models"
)

// ======================
// TAMPIL DATA
// ======================
func InformasiTampil(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var data []models.Informasi
	db.Find(&data)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// ======================
// TAMBAH DATA
// ======================
func InformasiTambah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var input models.Informasi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"error":  err.Error(),
		})
		return
	}

	db.Create(&input)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   input,
	})
}

// ======================
// UPDATE DATA
// ======================
func InformasiUbah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")

	var data models.Informasi
	if err := db.First(&data, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": false,
			"pesan":  "Data tidak ditemukan",
		})
		return
	}

	var input models.Informasi
	c.ShouldBindJSON(&input)

	db.Model(&data).Updates(input)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// ======================
// DELETE DATA
// ======================
func InformasiHapus(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")

	db.Delete(&models.Informasi{}, id)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Data berhasil dihapus",
	})
}