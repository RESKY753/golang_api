package nilaicontroller // Mendefinisikan nama package agar bisa di-import oleh main.go

import (
	"encoding/json" // Library standar Go untuk mengelola tipe data JSON (seperti json.Number di fungsi Delete)
	"net/http"      // Library standar Go untuk kode status HTTP (200 OK, 400 Bad Request, 404 Not Found, dll)

	"github.com/RESKY753/golang_api/models" // Mengimpor folder models buatanmu agar bisa mengakses variabel DB dan struct Nilai
	"github.com/gin-gonic/gin"              // Mengimpor framework Gin untuk menangani request & response HTTP
	"gorm.io/gorm"                          // Mengimpor GORM untuk mengecek jenis error database (seperti gorm.ErrRecordNotFound)
)

// Index: Menampilkan semua data nilai (GET /api/nilai)
func Index(c *gin.Context) { // Parameter 'c' berisi semua informasi request masuk dan alat untuk mengirim response keluar

	var nilai []models.Nilai // Menyiapkan slice (array dinamis) kosong bertipe struct Nilai untuk menampung banyak baris data

	// Preload("Siswa") & Preload("Mapel") = JOIN ke tabel siswa & mapel (mirip Nilai::with(['siswa', 'mapel']) di Laravel)
	// Find(&nilai) = SELECT * FROM nilais, lalu hasilnya diisikan ke alamat memori variabel 'nilai' (&)
	models.DB.Preload("Siswa").Preload("Mapel").Find(&nilai)

	// Mengirim response berstatus 200 OK dengan format JSON berisi kunci "nilai"
	c.JSON(http.StatusOK, gin.H{"nilai": nilai})
}

// Create: Menyimpan data nilai baru (POST /api/nilai/create)
func Create(c *gin.Context) {
	var nilai models.Nilai // Menyiapkan 1 wadah struct Nilai kosong untuk menampung data inputan user

	// ShouldBindJSON(&nilai) = Membaca JSON dari body request (Postman) dan memasukkannya ke struct 'nilai'
	// Jika format JSON salah atau tipe datanya tidak cocok (misal nilai diisi huruf), blok 'if err != nil' akan berjalan
	if err := c.ShouldBindJSON(&nilai); err != nil {
		// Menghentikan proses (Abort) dan mengirim error 400 Bad Request beserta pesan kesalahannya
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return // Keluar dari fungsi Create agar baris di bawahnya tidak ikut dieksekusi
	}

	// CATATAN PENTING DI BARIS INI:
	// Create(&nilai) = INSERT INTO nilais (...) VALUES (...)
	// Namun, .Preload(...) tidak berefek saat proses Create(), jadi objek 'siswa' dan 'mapel' di response JSON akan tetap kosong.
	// Kalau ingin objek siswa & mapel ikut muncul di JSON hasil Create, jalankan First() setelah Create():
	// models.DB.Create(&nilai)
	// models.DB.Preload("Siswa").Preload("Mapel").First(&nilai, nilai.Id)
	models.DB.Preload("Siswa").Preload("Mapel").Create(&nilai)

	// Mengirim kembali data yang baru saja tersimpan beserta ID barunya dengan status 200 OK
	c.JSON(http.StatusOK, gin.H{"nilai": nilai})
}

// Edit: Mengambil 1 data nilai spesifik berdasarkan ID di URL (GET /api/nilai/edit/:id)
func Edit(c *gin.Context) {
	var nilai models.Nilai // Menyiapkan 1 wadah struct Nilai kosong

	id := c.Param("id") // Mengambil parameter ':id' dari alamat URL (misal: /api/nilai/edit/5 -> id = "5")

	// First(&nilai, id) = SELECT * FROM nilais WHERE id = 5 LIMIT 1 (sekaligus memuat relasi Siswa & Mapel)
	// .Error mengecek apakah query tersebut menghasilkan error
	if err := models.DB.Preload("Siswa").Preload("Mapel").First(&nilai, id).Error; err != nil {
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
	c.JSON(http.StatusOK, gin.H{"nilai": nilai})
}

// Update: Mengubah data nilai yang sudah ada berdasarkan ID (PUT /api/nilai/update/:id)
func Update(c *gin.Context) {
	var nilai models.Nilai // Menyiapkan wadah struct untuk menampung data baru dari JSON

	id := c.Param("id") // Mengambil ID data yang mau diubah dari URL

	// Membaca data JSON baru yang dikirim lewat Postman ke dalam struct 'nilai'
	if err := c.ShouldBindJSON(&nilai); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// Model(&nilai) = Menentukan tabel target ('nilais')
	// Where("id = ?", id) = Kondisi filter agar tidak semua baris ikut ter-update (tanda '?' mencegah SQL Injection)
	// Updates(&nilai) = Menjalankan query UPDATE hanya pada kolom yang dikirim di JSON
	// .RowsAffected == 0 = Mengecek apakah ada baris yang berubah; jika 0 (ID tidak ada atau datanya sama persis), anggap gagal
	if models.DB.Model(&nilai).Where("id = ?", id).Updates(&nilai).RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Tidak dapat mengupdate data"})
		return
	}

	// Mengirim pesan sukses jika minimal 1 baris di database berhasil diperbarui
	c.JSON(http.StatusOK, gin.H{"message": "data berhasil diubah"})
}

// Delete: Menghapus data nilai dari database (DELETE /api/nilai/delete/:id)
func Delete(c *gin.Context) {
	var nilai models.Nilai // Menyiapkan struct Nilai sebagai penanda tabel mana yang akan dihapus datanya

	// Membuat struct sementara (anonymous struct) khusus untuk menangkap input {"id": ...} dari JSON body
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
	if models.DB.Delete(&nilai, id).RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "tidak dapat menghapus data"})
		return
	}

	// Mengirim pesan sukses jika data berhasil terhapus
	c.JSON(http.StatusOK, gin.H{"message": "data berhasil dihapus"})
}