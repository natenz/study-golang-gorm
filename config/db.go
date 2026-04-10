// package config

// import (
// 	"context"
// 	"fmt"

// 	"github.com/jackc/pgx/v5"
// )

// var DB *pgx.Conn

// func ConnectDB() {
//     connStr := "postgres://postgres:natz098@localhost:5432/go_db"

//     conn, err := pgx.Connect(context.Background(), connStr)
//     if err != nil {
//         panic(err)
//     }

//     fmt.Println("Connected to DB 🚀")
//     DB = conn
// }

package config

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=postgres password=natz098 dbname=go_db port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to DB with GORM 🚀")
	DB = db
}