package usercontroller

	import (
	"net/http"
	"strings"
	"gorm.io/gorm"
	"github.com/RESKY753/golang_api/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)


// Index: Hanya mengambil daftar user yang memiliki role 'siswa'
func Index(c *gin.Context) {
	// Slice kosong untuk menampung hasil query daftar siswa
	var siswa []models.User

	// Menjalankan SELECT * FROM users WHERE role = 'siswa' dan menyimpannya ke slice siswa
	models.DB.Where("role = ?", "siswa").Find(&siswa)

	// Mengirimkan daftar siswa dalam format JSON dengan key "siswa"
	c.JSON(http.StatusOK, gin.H{"siswa": &siswa})
}

// Create: Digunakan guru untuk menambahkan akun siswa baru beserta password awal
func Create(c *gin.Context) {
	// Struct untuk menangkap input dari form tambah siswa di Laravel
	var input struct {
		Nama     string `json:"nama" binding:"required"`
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Role     string `json:"role"`
		Kelas    string `json:"kelas"`
	}

	// Validasi input JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// Mengenkripsi password siswa baru dengan bcrypt sebelum masuk database
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	// Set default role menjadi 'siswa' jika tidak dikirimkan
	role := input.Role
	if role == "" {
		role = "siswa"
	}

	// Membuat objek User baru
	user := models.User{
		Nama:     input.Nama,
		Username: input.Username,
		Password: string(hashedPassword),
		Role:     role,
		Kelas:    input.Kelas,
	}

	// Menyimpan ke database; gagal jika username sudah ada
	if err := models.DB.Create(&user).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Username sudah digunakan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User berhasil ditambahkan", "user": user})
}

func Edit(c *gin.Context){
	var siswa models.User

	id := c.Param("id")
// First(&siswa, id) = SELECT * FROM siswas WHERE id = 5 LIMIT 1 (sekaligus memuat relasi Siswa & Mapel)
	// .Error mengecek apakah query tersebut menghasilkan error
	if err := models.DB.First(&siswa, id).Error; err != nil {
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
	c.JSON(http.StatusOK, gin.H{"siswa": &siswa })
}

// Update: Mengubah data siswa yang sudah ada berdasarkan ID (PUT /api/siswa/update/:id)
func Update(c *gin.Context) {
	var siswa models.User // Menyiapkan wadah struct untuk menampung data baru dari JSON

	id := c.Param("id") // Mengambil ID data yang mau diubah dari URL

	// Membaca data JSON baru yang dikirim lewat Postman ke dalam struct 'siswa'
	if err := c.ShouldBindJSON(&siswa); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// Model(&siswa) = Menentukan tabel target ('siswas')
	// Where("id = ?", id) = Kondisi filter agar tidak semua baris ikut ter-update (tanda '?' mencegah SQL Injection)
	// Updates(&siswa) = Menjalankan query UPDATE hanya pada kolom yang dikirim di JSON
	// .RowsAffected == 0 = Mengecek apakah ada baris yang berubah; jika 0 (ID tidak ada atau datanya sama persis), anggap gagal
	if models.DB.Model(&siswa).Where("id = ?", id).Updates(&siswa).RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Tidak dapat mengupdate data"})
		return
	}

	// Mengirim pesan sukses jika minimal 1 baris di database berhasil diperbarui
	c.JSON(http.StatusOK, gin.H{"message": "data berhasil diubah"})
}

// Delete: Menghapus akun user berdasarkan parameter ID di URL
func Delete(c *gin.Context) {
	var user models.User
	// Mengambil siswa parameter :id dari URL (/api/users/delete/:id)
	id := c.Param("id")

	// Menjalankan perintah DELETE WHERE id = ? dan menyimpan hasil eksekusinya ke variabel result
	result := models.DB.Delete(&user, id)

	// Mengecek apakah terjadi error pada level database (seperti Foreign Key Constraint)
	if result.Error != nil {
		// Jika pesan error mengandung kode MySQL 1451 atau "foreign key", kirim peringatan ramah
		if strings.Contains(result.Error.Error(), "1451") || strings.Contains(result.Error.Error(), "foreign key") {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"message": "User tidak dapat dihapus karena masih memiliki data siswa!",
			})
			return
		}
		// Untuk error database lainnya, kirim status 500
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": result.Error.Error()})
		return
	}

	// Jika tidak ada error SQL tapi baris yang terhapus 0, artinya ID tidak ditemukan di tabel
	if result.RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Data user tidak ditemukan"})
		return
	}

	// Mengirim konfirmasi bahwa user berhasil dihapus
	c.JSON(http.StatusOK, gin.H{"message": "User berhasil dihapus"})
}