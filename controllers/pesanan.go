package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main/models"
)

type InputPesanan struct {
	NamaProduk string  `json:"nama_produk" binding:"required"`
	Harga      float64 `json:"harga" binding:"required"`
	Jumlah     int     `json:"jumlah" binding:"required"`
}

func PesananTambah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var input InputPesanan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"error":  err.Error(),
		})
		return
	}

	total := input.Harga * float64(input.Jumlah)

	diskon := 0.0
	tipe := "Regular"

	if total > 500000 {
		diskon = total * 0.10
		tipe = "Gold"
	}

	totalBayar := total - diskon

	data := models.Pesanan{
		NamaProduk:    input.NamaProduk,
		Harga:         input.Harga,
		Jumlah:        input.Jumlah,
		Diskon:        diskon,
		TotalHarga:    totalBayar,
		TipePelanggan: tipe,
	}

	db.Create(&data)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// Tampil Pesanan

func PesananTampil(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var data []models.Pesanan
	db.Find(&data)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// Hapus Pesanan

func PesananHapus(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")
	db.Delete(&models.Pesanan{}, id)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Data dihapus",
	})
}