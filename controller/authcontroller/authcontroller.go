package authcontroller

import (
	"net/http" // Menyediakan konstanta status HTTP (200 OK, 400 Bad Request, 401 Unauthorized, dll)
	"time"     // Digunakan untuk menghitung waktu kadaluarsa (expired) token JWT

	"github.com/RESKY753/golang_api/models" // Mengimpor model dan koneksi DB dari folder models
	"github.com/gin-gonic/gin"             // Framework web Gin untuk menangani request & response
	"github.com/golang-jwt/jwt/v5"       // Library pembuat dan pemverifikasi JSON Web Token (JWT)
	"golang.org/x/crypto/bcrypt"           // Library enkripsi password satu arah (hashing)
)

// Kunci rahasia server untuk menandatangani token JWT (jangan dibagikan ke publik)
var JwtKey = []byte("kunci_rahasia_siakad_2026")

// Register: Endpoint untuk mendaftarkan akun baru
func Register(c *gin.Context) {
	// Struct sementara untuk menampung dan memvalidasi data JSON yang dikirim client
	var input struct {
		Nama     string `json:"nama" binding:"required"`     // Wajib diisi
		Username string `json:"username" binding:"required"` // Wajib diisi
		Password string `json:"password" binding:"required"` // Wajib diisi
		Role     string `json:"role"`                        // Opsional (default 'siswa')
		Kelas    string `json:"kelas"`                       // Opsional
	}

	// Membaca JSON dari request body ke variabel input; jika gagal/tidak lengkap, langsung tolak (400)
	if err := c.ShouldBindJSON(&input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// Mengubah password teks biasa menjadi hash acak menggunakan algoritma bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	// Jika proses enkripsi gagal, hentikan proses dan kirim error server (500)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengenkripsi password"})
		return
	}

	// Menentukan role default jika client tidak mengirimkan field role
	role := input.Role
	if role == "" {
		role = "siswa"
	}

	// Menyusun data ke dalam struct models.User yang siap disimpan ke database
	user := models.User{
		Nama:     input.Nama,
		Username: input.Username,
		Password: string(hashedPassword), // Konversi byte hash menjadi string
		Role:     role,
		Kelas:    input.Kelas,
	}

	// Menyimpan data user baru ke MySQL; jika error (misal username duplikat), kembalikan status 400
	if err := models.DB.Create(&user).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Username sudah terdaftar"})
		return
	}

	// Mengirim respon sukses beserta data user (tanpa field password karena sudah ada tag json:"-")
	c.JSON(http.StatusOK, gin.H{
		"message": "Registrasi berhasil",
		"user":    user,
	})
}

// Login: Endpoint untuk memverifikasi kredensial dan mengeluarkan token JWT
func Login(c *gin.Context) {
	// Struct sementara untuk menangkap input username dan password saat login
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	// Validasi format JSON yang masuk; tolak jika username atau password kosong
	if err := c.ShouldBindJSON(&input); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Username dan password wajib diisi"})
		return
	}

	// Deklarasi variabel untuk menampung hasil pencarian user dari database
	var user models.User
	// Mencari satu baris data di tabel users yang kolom username-nya cocok dengan input.Username
	if err := models.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		// Jika username tidak ditemukan, kirim status 401 Unauthorized
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Username atau password salah"})
		return
	}

	// Membandingkan hash password di database dengan password mentah yang diketik user saat login
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		// Jika password tidak cocok, kirim status 401 Unauthorized
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Username atau password salah"})
		return
	}

	// Menyusun payload/data identitas yang akan ditanam di dalam token JWT (Claims)
	claims := jwt.MapClaims{
		"user_id":  user.Id,                               // ID pemilik token
		"username": user.Username,                         // Username pemilik token
		"role":     user.Role,                             // Role user ('guru' atau 'siswa')
		"exp":      time.Now().Add(24 * time.Hour).Unix(), // Token otomatis hangus setelah 24 jam
	}

	// Membuat objek token baru menggunakan algoritma tanda tangan HS256 dan payload claims di atas
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Menandatangani token dengan kunci rahasia server (JwtKey) hingga menjadi string acak panjang
	tokenString, err := token.SignedString(JwtKey)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat token"})
		return
	}

	// Mengirimkan token JWT dan profil user ke frontend (Laravel)
	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"token":   tokenString,
		"user":    user,
	})
}