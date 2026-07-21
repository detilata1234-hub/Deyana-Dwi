package main

import (
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	jwtV3 "github.com/appleboy/gin-jwt/v3"
	jwt "github.com/golang-jwt/jwt/v5" 

	"main/controllers"
	"main/models"
	"main/wa"
	"main/ai"
	"main/telegram"
)

func main() {

	godotenv.Load()

	port := os.Getenv("PORT")

	db := koneksi()

	db.AutoMigrate(&models.Suhu{})
	db.AutoMigrate(&models.Informasi{})
	db.AutoMigrate(&models.User{})
	db.AutoMigrate(&models.Pesanan{})
	db.AutoMigrate(&models.Dokumen{})
	db.AutoMigrate(&models.Pesan{})

	r := gin.Default()

	// ================= JWT =================
	authMiddleware, _ := jwtV3.New(&jwtV3.GinJWTMiddleware{
		Realm:       "test zone",
		Key:         []byte("secret key"),
		Timeout:     time.Hour,
		MaxRefresh:  time.Hour,
		IdentityKey: "id",

		Authenticator: controllers.UserLogin,

		PayloadFunc: func(data any) jwt.MapClaims { 
			if v, ok := data.(models.User); ok {
				return jwt.MapClaims{
					"id":       v.ID,
					"username": v.Username,
				}
			}
			return jwt.MapClaims{}
		},

		IdentityHandler: func(c *gin.Context) any {
			claims := jwtV3.ExtractClaims(c)
			return claims["id"]
		},

		Unauthorized: func(c *gin.Context, code int, message string) {
			c.JSON(code, gin.H{
				"status": false,
				"error":  message,
			})
		},
	})

	r.Use(cors.Default())

	// simpan db ke gin context
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
	})

	// ================= ROUTE PUBLIC =================
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": true,
			"pesan":  "Server berjalan",
		})
	})

	// LOGIN (tanpa middleware)
	r.POST("/login", authMiddleware.LoginHandler)

	// ================= ROUTE PRIVATE =================
	auth := r.Group("/backend")
	auth.Use(authMiddleware.MiddlewareFunc())

	// suhu
	auth.GET("/suhu", controllers.Tampil)
	auth.POST("/suhu", controllers.Tambah)
	auth.PUT("/suhu", controllers.Ubah)
	auth.DELETE("/suhu", controllers.Hapus)

	// informasi
	auth.GET("/informasi", controllers.InformasiTampil)
	auth.POST("/informasi", controllers.InformasiTambah)
	auth.PUT("/informasi/:id", controllers.InformasiUbah)
	auth.DELETE("/informasi/:id", controllers.InformasiHapus)

	// user 
	auth.GET("/user", controllers.UserTampil)
	auth.POST("/user", controllers.UserTambah)
	auth.PUT("/user/:id", controllers.UserUbah)
	auth.DELETE("/user/:id", controllers.UserHapus)

	// pesanan
	auth.GET("/pesanan", controllers.PesananTampil)
	auth.POST("/pesanan", controllers.PesananTambah)
	auth.DELETE("/pesanan/:id", controllers.PesananHapus)

	//drive
	auth.POST("/drive", controllers.DriveUpload) 
	auth.GET("/drive", controllers.DriveTampil)
	auth.GET("/drive/:id", controllers.DriveUnduh)

	//pesan
	auth.GET("/pesan", controllers.PesanTampil)
	auth.POST("/pesan", controllers.PesanTambah)
	auth.PUT("/pesan/:kode", controllers.PesanUbah)
	auth.DELETE("/pesan/:kode", controllers.PesanHapus)


// AI
auth.POST("/ai", controllers.ChatAI)

	
	go r.Run(":" + port)

	//
	//ai.MulaiChatAi()

	ai.InitAi()
	go telegram.InitBot()
	wa.InitWa(db)
}