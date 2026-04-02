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