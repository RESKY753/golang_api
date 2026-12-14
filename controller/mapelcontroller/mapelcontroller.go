package mapelcontroller

import (
	"net/http"
	"encoding/json"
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


		// First(&nilai, id) = SELECT * FROM nilais WHERE id = 5 LIMIT 1 (sekaligus memuat relasi Siswa & Mapel)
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

// Catatan: Karena di main.go rutenya memakai ':id' (/api/nilai/delete/:id), cara ini mewajibkan kamu tetap mengirim JSON body {"id": 1} di Postman
	var input struct {
		Id json.Number // json.Number memungkinkan input ID diterima baik berupa angka (1) maupun string ("1")
	}

	// Membaca JSON body {"id": ...} ke dalam variabel 'input'
	if err := c.ShouldBindJSON(&input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	id, _ := input.Id.Int64() // Mengonversi tipe json.Number menjadi angka bulat int64 (tanda '_' mengabaikan nilai error konversi)

	// Delete(&nilai, id) = DELETE FROM nilais WHERE id = ?
	// Jika RowsAffected == 0 (ID tidak ditemukan di tabel), kirim pesan gagal
	if models.DB.Delete(&mapel, id).RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "tidak dapat menghapus data"})
		return
	}

	// Mengirim pesan sukses jika data berhasil terhapus
	c.JSON(http.StatusOK, gin.H{"message": "data berhasil dihapus"})


}