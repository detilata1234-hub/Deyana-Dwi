package controllers

import (
	"main/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// tampil semua data
func PesanTampil(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	var pesan []models.Pesan

	db.Find(&pesan)

	c.JSON(200, gin.H{
		"status": true,
		"data":   pesan,
	})
}

// tambah data
func PesanTambah(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	var pesan models.Pesan

	if err := c.ShouldBindJSON(&pesan); err != nil {
		c.JSON(400, gin.H{
			"status": false,
			"error":  err.Error(),
		})
		return
	}

	db.Create(&pesan)

	c.JSON(200, gin.H{
		"status": true,
		"pesan":  "Data berhasil ditambah",
	})
}

// ubah data
func PesanUbah(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	kode := c.Param("kode")

	var pesan models.Pesan

	if db.First(&pesan, "kode = ?", kode).Error != nil {
		c.JSON(404, gin.H{
			"status": false,
			"pesan":  "Data tidak ditemukan",
		})
		return
	}

	var input models.Pesan

	c.ShouldBindJSON(&input)

	pesan.Balasan = input.Balasan

	db.Save(&pesan)

	c.JSON(200, gin.H{
		"status": true,
		"pesan":  "Data berhasil diubah",
	})
}

// hapus data
func PesanHapus(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	kode := c.Param("kode")

	db.Delete(&models.Pesan{}, "kode = ?", kode)

	c.JSON(200, gin.H{
		"status": true,
		"pesan":  "Data berhasil dihapus",
	})
}