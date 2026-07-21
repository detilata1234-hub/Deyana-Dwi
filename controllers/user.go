package controllers

import (
	"crypto/sha1"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	jwtV3 "github.com/appleboy/gin-jwt/v3"
	"gorm.io/gorm"
	"main/models"
)

// ======================
// STRUKTUR LOGIN
// ======================
type StrukturLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ======================
// TAMPIL DATA USER
// ======================
func UserTampil(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var data []models.User
	db.Find(&data)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// ======================
// TAMBAH USER
// ======================
func UserTambah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"error":  err.Error(),
		})
		return
	}

	// ENKRIPSI PASSWORD
	sha := sha1.New()
	sha.Write([]byte(input.Password))
	input.Password = fmt.Sprintf("%x", sha.Sum(nil))

	db.Create(&input)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   input,
	})
}

// ======================
// UPDATE USER
// ======================
func UserUbah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")

	var data models.User
	if err := db.First(&data, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": false,
			"pesan":  "User tidak ditemukan",
		})
		return
	}

	var input models.User
	c.ShouldBindJSON(&input)

	// HASH PASSWORD JIKA DIUBAH
	if input.Password != "" {
		sha := sha1.New()
		sha.Write([]byte(input.Password))
		input.Password = fmt.Sprintf("%x", sha.Sum(nil))
	}

	db.Model(&data).Updates(input)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// ======================
// HAPUS USER
// ======================
func UserHapus(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")

	db.Delete(&models.User{}, id)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "User berhasil dihapus",
	})
}

// ======================
// LOGIN USER (JWT)
// ======================
func UserLogin(c *gin.Context) (any, error) {
	db := c.MustGet("db").(*gorm.DB)

	var dataLogin StrukturLogin
	if err := c.ShouldBindJSON(&dataLogin); err != nil {
		return nil, jwtV3.ErrMissingLoginValues
	}

	// ENKRIPSI PASSWORD
	sha := sha1.New()
	sha.Write([]byte(dataLogin.Password))
	encrypted := fmt.Sprintf("%x", sha.Sum(nil))

	var user models.User
	cek := db.Where("username = ?", dataLogin.Username).
		Where("password = ?", encrypted).
		First(&user)

	if cek.Error == nil {
		return user, nil
	}

	return nil, jwtV3.ErrFailedAuthentication
}