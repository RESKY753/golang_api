package models

type Siswa struct{
	Id int64 `gorm:"primaryKey" json:"id"`
	NamaSiswa string `gorm:"type:varchar(70)" json:"nama_siswa"`
	Kelas string `gorm:"type:varchar(30)" json:"kelas"`
}