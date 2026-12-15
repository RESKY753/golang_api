package models

type Nilai struct {
	Id      int64 `gorm:"primaryKey" json:"id"`
	UserId int64 `gorm:"not null" json:"siswa_id"`
	MapelId int64 `gorm:"not null" json:"mapel_id"`
	Nilai   int16 `gorm:"not null" json:"nilai"`

	User User `gorm:"foreignKey:UserId;references:Id" json:"user"`
	Mapel Mapel `gorm:"foreignKey:MapelId;references:Id" json:"mapel"`
}