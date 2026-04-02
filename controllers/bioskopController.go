package controllers

import (
	"bioskop-api/config" // Import package config
	"net/http"
	"github.com/gin-gonic/gin"
)

type Bioskop struct {
	ID     int     `json:"id"`
	Nama   string  `json:"nama"`
	Lokasi string  `json:"lokasi"`
	Rating float64 `json:"rating"`
}

func CreateBioskop(c *gin.Context) {
	var newBioskop Bioskop

	if err := c.ShouldBindJSON(&newBioskop); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	if newBioskop.Nama == "" || newBioskop.Lokasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama & Lokasi wajib diisi"})
		return
	}

	query := `INSERT INTO bioskop (nama, lokasi, rating) VALUES ($1, $2, $3) RETURNING id`
	
	// Memakai config.DB
	err := config.DB.QueryRow(query, newBioskop.Nama, newBioskop.Lokasi, newBioskop.Rating).Scan(&newBioskop.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": newBioskop})

}

func GetBioskop(c *gin.Context) {
	var results []Bioskop

	// Query untuk mengambil semua data
	sqlStatement := `SELECT * FROM bioskop`

	rows, err := config.DB.Query(sqlStatement)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var b Bioskop
		err = rows.Scan(&b.ID, &b.Nama, &b.Lokasi, &b.Rating)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal scanning data"})
			return
		}
		results = append(results, b)
	}

	// Jika data kosong, tampilkan array kosong [], bukan null
	if results == nil {
		results = []Bioskop{}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil semua data bioskop",
		"data":    results,
	})
}

// --- READ BY ID ---
func GetBioskopByID(c *gin.Context) {
	id := c.Param("id")
	var b Bioskop

	err := config.DB.QueryRow("SELECT id, nama, lokasi, rating FROM bioskop WHERE id = $1", id).
		Scan(&b.ID, &b.Nama, &b.Lokasi, &b.Rating)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bioskop tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, b)
}

func UpdateBioskop(c *gin.Context) {
	id := c.Param("id")
	var b Bioskop

	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data salah"})
		return
	}

	// Validasi input
	if b.Nama == "" || b.Lokasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama dan Lokasi tidak boleh kosong"})
		return
	}

	query := `UPDATE bioskop SET nama=$1, lokasi=$2, rating=$3 WHERE id=$4`
	res, err := config.DB.Exec(query, b.Nama, b.Lokasi, b.Rating, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update data"})
		return
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui"})
}

func DeleteBioskop(c *gin.Context) {
	id := c.Param("id")

	res, err := config.DB.Exec("DELETE FROM bioskop WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal hapus data"})
		return
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Bioskop berhasil dihapus"})
}