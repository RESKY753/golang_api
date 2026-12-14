package routes

import(
	"github.com/RESKY753/golang_api/controller/mapelcontroller"
	"github.com/RESKY753/golang_api/controller/nilaicontroller"
	"github.com/RESKY753/golang_api/controller/siswacontroller"
	"github.com/gin-gonic/gin"
)

func  SetupRoutes(r *gin.Engine){
	api := r.Group("/api") // /api sudah otomatis terpanggil dengan api.
	{

	// ================nilai=================
	api.GET("/nilai", nilaicontroller.Index)
	api.POST("/nilai/create", nilaicontroller.Create)
	api.GET("/nilai/edit/:id", nilaicontroller.Edit)
	api.PUT("/nilai/update/:id", nilaicontroller.Update)
	api.DELETE("/nilai/delete/:id", nilaicontroller.Delete)

	// ========================mapel==========================
	api.GET("/mapel", mapelcontroller.Index)
	api.POST("/mapel/create", mapelcontroller.Create)
	api.GET("/mapel/edit/:id", mapelcontroller.Edit)
	api.PUT("/mapel/update/:id", mapelcontroller.Update)
	api.DELETE("/mapel/delete/:id", mapelcontroller.Delete)

	// ==========================siswa===========================
	api.GET("/siswa", siswacontroller.Index)
	api.POST("/siswa/create", siswacontroller.Create)
	api.GET("/siswa/edit/:id", siswacontroller.Edit)
	api.PUT("/siswa/update/:id", siswacontroller.Update)
	api.DELETE("/siswa/delete/:id", siswacontroller.Delete)
	}
}