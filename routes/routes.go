package routes

import (
	"github.com/RESKY753/golang_api/controller/authcontroller"
	"github.com/RESKY753/golang_api/controller/mapelcontroller"
	"github.com/RESKY753/golang_api/controller/nilaicontroller"
	"github.com/RESKY753/golang_api/controller/usercontroller"
	"github.com/RESKY753/golang_api/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRoutes mengatur seluruh daftar URL endpoint yang tersedia pada server Gin
func SetupRoutes(r *gin.Engine) {
	// Mengelompokkan semua endpoint di bawah awalan URL "/api"
	api := r.Group("/api")
	{
		// Rute Publik: Boleh diakses siapa saja tanpa perlu membawa token JWT
		api.POST("/register", authcontroller.Register)
		api.POST("/login", authcontroller.Login)

		// Membuat sub-grup rute yang wajib melewati pengecekan token
		protected := api.Group("/")
		// Memasang AuthMiddleware sebagai satpam untuk seluruh rute di dalam grup "protected"
		protected.Use(middleware.AuthMiddleware())
		{
			// Endpoint manajemen akun Guru & Siswa
			protected.GET("/users", usercontroller.Index)
			protected.POST("/user/create", usercontroller.Create)
			protected.GET("user/edit/:id", usercontroller.Edit)
			protected.PUT("user/update/:id", usercontroller.Update)
			protected.DELETE("/users/delete/:id", usercontroller.Delete)

			// Endpoint manajemen Nilai Akademik
			protected.GET("/nilai", nilaicontroller.Index)
			protected.GET("/nilaisaya", nilaicontroller.NilaiSaya)
			protected.POST("/nilai/create", nilaicontroller.Create)
			protected.GET("/nilai/edit/:id", nilaicontroller.Edit)
			protected.PUT("/nilai/update/:id", nilaicontroller.Update)
			protected.DELETE("/nilai/delete/:id", nilaicontroller.Delete)

			// Endpoint manajemen Mata Pelajaran
			protected.GET("/mapel", mapelcontroller.Index)
			protected.POST("/mapel/create", mapelcontroller.Create)
			protected.GET("/mapel/edit/:id", mapelcontroller.Edit)
			protected.PUT("/mapel/update/:id", mapelcontroller.Update)
			protected.DELETE("/mapel/delete/:id", mapelcontroller.Delete)
		}
	}
}