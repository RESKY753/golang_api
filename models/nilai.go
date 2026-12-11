package models

//struct NIlai kalau di php namanya class
type Nilai struct{
	Id 	   int64 `gorm:"primaryKey" json:"id"`
	NamaSiswa 	string `gorm:"type:varchar(70)" json:"nama_siswa"`
	Mapel 	   string `gorm:"type:enum('Matematika', 'Indonesia', 'Coding')" json:"mapel"`
	Nilai 	   int16 `gorm:"type:integer" json:"nilai"`
}