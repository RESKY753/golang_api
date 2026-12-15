package models

type User struct {
	Id       int64  `gorm:"primaryKey" json:"id"`
	Nama     string `gorm:"type:varchar(100)" json:"nama"`
	Username string `gorm:"type:varchar(50);unique" json:"username"`
	Password string `gorm:"type:varchar(255)" json:"-"` // Tidak ikut terkirim di JSON
	Role     string `gorm:"type:enum('guru', 'siswa');default:'siswa';not null" json:"role"`
	Kelas    string `gorm:"type:varchar(30)" json:"kelas"` // Diisi jika role = 'siswa', dikosongkan jika 'guru'
}