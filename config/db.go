package config

import (
	"database/sql"
	"fmt"
	"os" // Tambahkan ini

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	// Mengambil variabel dari Railway sesuai gambar 2
	// Kita gunakan format string psqlInfo seperti instruksi gambar 1
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("PGHOST"),
		os.Getenv("PGPORT"),
		os.Getenv("PGUSER"),
		os.Getenv("PGPASSWORD"),
		os.Getenv("PGDATABASE"),
	)

	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}

	err = DB.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected to database!")
}