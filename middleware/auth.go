// Mendeklarasikan nama package sesuai dengan nama foldernya (middleware)
package middleware

import (
	"net/http" // Mengimpor konstanta status HTTP seperti 401 Unauthorized
	"strings"  // Mengimpor fungsi manipulasi teks (HasPrefix dan TrimPrefix)

	"github.com/RESKY753/golang_api/controller/authcontroller" // Mengimpor variabel kunci rahasia JwtKey dari authcontroller
	"github.com/gin-gonic/gin"                                 // Mengimpor framework Gin
	"github.com/golang-jwt/jwt/v5"                           // Mengimpor library pemverifikasi token JWT
)

// AuthMiddleware adalah fungsi "satpam" yang mencegat setiap request sebelum masuk ke controller utama
func AuthMiddleware() gin.HandlerFunc {
	// Mengembalikan fungsi handler yang menerima konteks request-response Gin (c)
	return func(c *gin.Context) {
		// 1. Mengambil isi header "Authorization" yang dikirim oleh client (misal: Laravel Http::withToken)
		authHeader := c.GetHeader("Authorization")

		// 2. Mengecek apakah header kosong atau tidak diawali format standar "Bearer "
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			// Menghentikan request seketika (Abort) dan membalas error 401 Unauthorized
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Akses ditolak, silakan login terlebih dahulu"})
			return // Keluar dari fungsi agar kode di bawahnya tidak dijalankan
		}

		// 3. Memotong teks "Bearer " di bagian depan sehingga tersisa kode token JWT-nya saja
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 4. Mem-parsing dan memverifikasi tanda tangan digital token menggunakan kunci rahasia JwtKey
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Mengembalikan kunci rahasia server untuk mencocokkan keaslian stempel token
			return authcontroller.JwtKey, nil
		})

		// 5. Mengecek jika token gagal dibaca (error), dipalsukan, atau waktu berlakunya (exp) sudah habis
		if err != nil || !token.Valid {
			// Tolak akses dengan status 401 Unauthorized
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Token tidak valid atau sudah kadaluarsa"})
			return // Keluar dari fungsi
		}

		// 6. Jika token asli dan masih berlaku, simpan data klaim (user_id & role) ke context Gin (opsional, berguna jika dibutuhkan controller)
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("user_id", claims["user_id"])
			c.Set("role", claims["role"])
		}

		// 7. Melanjutkan perjalanan request ke fungsi controller tujuan (misal: nilaicontroller.Index)
		c.Next()
	}
}