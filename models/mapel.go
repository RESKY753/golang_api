package models

type Mapel struct{
	Id int64 `gorm:"primaryKey" json:"id"`
	NamaMapel string `gorm:"type:varchar(25)" json:"nama_mapel"`
}