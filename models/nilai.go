package models

type Nilai struct {
	Id      int64 `gorm:"primaryKey" json:"id"`
	SiswaId int64 `json:"siswa_id"`
	MapelId int64 `json:"mapel_id"`
	Nilai   int16 `gorm:"type:integer" json:"nilai"`

	Siswa Siswa `gorm:"foreignKey:SiswaId;references:Id" json:"siswa"`
	Mapel Mapel `gorm:"foreignKey:MapelId;references:Id" json:"mapel"`
}