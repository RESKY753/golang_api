package mapelcontroller

import (
	"net/http"
	"strings"
	"github.com/RESKY753/golang_api/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Index(c *gin.Context){
	var mapel []models.Mapel

	models.DB.Find(&mapel)

	c.JSON(http.StatusOK, gin.H{"mapel" : &mapel})

}

func Create(c *gin.Context){
	var mapel models.Mapel


	if err := c.ShouldBindJSON(&mapel); err != nil {
		// Menghentikan proses (Abort) dan mengirim error 400 Bad Request beserta pesan kesalahannya
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return // Keluar dari fungsi Create agar baris di bawahnya tidak ikut dieksekusi
	}

		models.DB.Create(&mapel)
	
		c.JSON(http.StatusOK, gin.H{"mapel": mapel})


}

func Edit(c *gin.Context){
	var mapel models.Mapel

	id := c.Param("id")


		// First(&nilai, id) = SELECT * FROM nilais WHERE id = 5 LIMIT 1 (sekaligus memuat relasi mapel & Mapel)
	// .Error mengecek apakah query tersebut menghasilkan error
	if err := models.DB.First(&mapel, id).Error; err != nil {
		switch err { // Mengecek jenis error yang terjadi
		case gorm.ErrRecordNotFound: // Jika errornya karena data dengan ID tersebut memang tidak ada di database
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"}) // Kirim status 404 Not Found
			return

		default: // Jika errornya karena hal lain (misal koneksi MySQL terputus atau query salah)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": err.Error()}) // Kirim status 500 Server Error
			return
		}
	}

	// Jika data ditemukan, kirim data tersebut dalam bentuk JSON dengan status 200 OK
	c.JSON(http.StatusOK, gin.H{"mapel": mapel})
}

func Update(c *gin.Context){
	var mapel models.Mapel

	id := c.Param("id")
	
	if err := c.ShouldBindJSON(&mapel); err != nil{
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : err.Error()})
		return
	}

	if models.DB.Model(&mapel).Where("id = ?", id).Updates(&mapel).RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : "tidak dapat mengubah data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message" : "data berhasil diubah"})
	
}

func Delete(c *gin.Context){
var mapel models.Mapel

	id := c.Param("id")

	result := models.DB.Delete(&mapel, id)

	// 1. Cek jika terjadi error dari MySQL (misal Foreign Key Constraint Error 1451)
	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "1451") || strings.Contains(result.Error.Error(), "foreign key") {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"message": "mapel tidak dapat dihapus karena masih memiliki data nilai!",
			})
			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"message": "Terjadi kesalahan server: " + result.Error.Error(),
		})
		return
	}

	// 2. Cek jika ID mapel memang tidak ditemukan
	if result.RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"message": "Data mapel tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data mapel berhasil dihapus"})
}