package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// 1. Konfigurasi Database
const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "postgres" // Sesuaikan dengan password PostgreSQL kamu
	dbname   = "db_bioskop" // Sesuaikan dengan nama database kamu
)

var (
	db  *sql.DB
	err error
)

// 2. Struktur Data (Model) sesuai atribut soal
type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama"`
	Lokasi string  `json:"lokasi"`
	Rating float64 `json:"rating"`
}

// 3. Fungsi Koneksi Database
func initDB() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected to database")
}

// 4. Handler / Function untuk Create Bioskop (Endpoint POST)
func CreateBioskop(c *gin.Context) {
	var newBioskop Bioskop

	// Ambil data dari JSON
	if err := c.ShouldBindJSON(&newBioskop); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	// Validasi: Nama dan Lokasi tidak boleh kosong
	if newBioskop.Nama == "" || newBioskop.Lokasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Nama dan Lokasi tidak boleh kosong",
		})
		return
	}

	// SQL Query menggunakan QueryRow untuk mendapatkan ID yang baru dibuat
	sqlStatement := `
		INSERT INTO bioskop (nama, lokasi, rating)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	err = db.QueryRow(sqlStatement, newBioskop.Nama, newBioskop.Lokasi, newBioskop.Rating).
		Scan(&newBioskop.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database"})
		return
	}

	// Response Sukses
	c.JSON(http.StatusCreated, gin.H{
		"message": "Bioskop berhasil ditambahkan",
		"data":    newBioskop,
	})
}

// 5. Main Function
func main() {
	// Jalankan koneksi DB
	initDB()
	defer db.Close()

	// Setup Gin Router
	r := gin.Default()

	// Endpoint sesuai tugas
	r.POST("/bioskop", CreateBioskop)

	// Jalankan server
	fmt.Println("Server running on port :8080")
	r.Run(":8080")
}