package nilaicontroller

// import gin gonic agar tidak error
import (
	"encoding/json"
	"net/http"

	"github.com/RESKY753/golang_api/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Index(c *gin.Context){

	var nilai []models.Nilai

	// mengambil semua data yang ada di db
	models.DB.Find(&nilai)
	c.JSON(http.StatusOK, gin.H{"nilai": nilai})

}

func Create(c *gin.Context){
	var nilai models.Nilai

	if err := c.ShouldBindJSON(&nilai); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : err.Error()})
		return
	}

	models.DB.Create(&nilai)
	c.JSON(http.StatusOK, gin.H{"nilai" : nilai})

}

func Edit(c *gin.Context){
	var  nilai models.Nilai

	id := c.Param("id")

	if err := models.DB.First(&nilai, id).Error; err != nil {
		switch err{
		case gorm.ErrRecordNotFound:
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message" : "Data tidak ditemukan"})
			return

		default:
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"nilai" : nilai})
}

func Update(c *gin.Context){
	var nilai models.Nilai

	id := c.Param("id")

	if err := c.ShouldBindJSON(&nilai); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : err.Error()})
		return
	}

	if models.DB.Model(&nilai).Where("id = ?", id).Updates(&nilai).RowsAffected == 0 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : "Tiidak dapat mengupdate data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message" : "data berhasil diubah"})
}

func Delete(c *gin.Context){
	var nilai models.Nilai

	var input struct {
		Id json.Number
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : err.Error()})
		return
	}

	id, _ := input.Id.Int64()

	if models.DB.Delete(&nilai, id).RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message" : "tidak dapat menghapus data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message" : "data berhasil dihapus"})

}