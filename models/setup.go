package models

// import gorm agar bisa tersambung ke mysql
import (
	"gorm.io/gorm"
	"gorm.io/driver/mysql"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(mysql.Open("root:@tcp(localhost:3306)/golang_api"))

	if err != nil{
		panic(err)
	}

	database.AutoMigrate(&Nilai{})

	DB = database
}