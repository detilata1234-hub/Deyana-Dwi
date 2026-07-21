package controllers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io/ioutil"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main/models"
)

// ======================
// UPLOAD FILE KE DRIVE
// ======================

func DriveUpload(c *gin.Context) {

	// ambil nama file
	fileName := c.PostForm("fileName")

	// ambil file upload
	file, _ := c.FormFile("file")

	// ambil mime type
	mimeType := file.Header.Get("Content-Type")

	// buka file
	fileOpen, _ := file.Open()
	defer fileOpen.Close()

	// baca isi file
	fileData, _ := ioutil.ReadAll(fileOpen)

	// ubah file menjadi base64
	data := base64.StdEncoding.EncodeToString(fileData)

	// membuat body json
	postBody, _ := json.Marshal(map[string]string{
		"fileName": fileName,
		"mimeType": mimeType,
		"data":     data,
	})

	requestBody := bytes.NewBuffer(postBody)

	// URL Google Apps Script
	urlGoogleScript := "https://script.google.com/macros/s/AKfycbztm1qd7C3ONurn4oZQPZ9e5OYjmdsXkPrvG7xynDMkBYskybNA8DCARaLT7WAW39Vz/exec"

	// kirim request POST
	res, err := http.Post(
		urlGoogleScript,
		"application/json; charset=UTF-8",
		requestBody,
	)

	// cek error koneksi
	if err != nil {

		c.JSON(500, gin.H{
			"status":     false,
			"kode_error": "ERR-DRIVE",
			"pesan":      "Gagal Upload",
		})

		return
	}

	defer res.Body.Close()

	// baca response body
	hasilBody, _ := ioutil.ReadAll(res.Body)

	hasilString := string(hasilBody)

	// konversi string json ke object
	var hasilJson map[string]interface{}

	json.Unmarshal(
		[]byte(hasilString),
		&hasilJson,
	)

	// ambil koneksi database
	db := c.MustGet("db").(*gorm.DB)

	// membuat objek dokumen baru
	dokumenBaru := models.Dokumen{
		NamaDokumen: hasilJson["filename"].(string),
		FileId:       hasilJson["fileId"].(string),
		FileUrl:      hasilJson["fileUrl"].(string),
	}

	// simpan ke database
	hasilDokumen := db.Create(&dokumenBaru)

	// response sukses
	c.JSON(http.StatusOK, gin.H{
		"status":     true,
		"pesan":      "Berhasil Upload",
		"data":       hasilJson,
		"tersimpan":  hasilDokumen.RowsAffected,
	})
}

// ======================
// TAMPIL DATA DOKUMEN
// ======================

func DriveTampil(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	var dokumen []models.Dokumen

	db.Find(&dokumen)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Berhasil Tampil",
		"data":   dokumen,
	})
}

// ======================
// DOWNLOAD FILE DRIVE
// ======================

func DriveUnduh(c *gin.Context) {

	id := c.Param("id")

	// request GET ke Google Apps Script
	res, err := http.Get(
		"https://script.google.com/macros/s/AKfycbztm1qd7C3ONurn4oZQPZ9e5OYjmdsXkPrvG7xynDMkBYskybNA8DCARaLT7WAW39Vz/exec?id=" + id,
	)

	// cek error
	if err != nil {

		c.JSON(500, gin.H{
			"status": false,
			"pesan":  "Gagal Unduh",
		})

		return
	}

	defer res.Body.Close()

	// baca response
	hasilBody, _ := ioutil.ReadAll(res.Body)

	hasilString := string(hasilBody)

	// konversi string json ke object
	var hasilJson map[string]interface{}

	json.Unmarshal(
		[]byte(hasilString),
		&hasilJson,
	)

	// ambil file base64 dan mime type
	fileBase64 := hasilJson["file"].(string)

	mimeType := hasilJson["mimeType"].(string)

	// decode base64 ke file binary
	file, _ := base64.StdEncoding.DecodeString(fileBase64)

	// set header mime type
	c.Writer.Header().Set("Content-Type", mimeType)

	// kirim file ke browser
	c.Writer.Write(file)
}