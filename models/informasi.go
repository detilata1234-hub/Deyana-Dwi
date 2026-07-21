package models

import (
	"gorm.io/gorm"
)

type Informasi struct {
	gorm.Model
	Judul      string `json:"judul"`
	Konten     string `json:"konten"`
	UrlDokumen string `json:"url_dokumen"`
}