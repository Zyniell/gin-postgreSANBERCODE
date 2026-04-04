package main

import (
	"bioskop-api/config"
	"bioskop-api/routers"
	"os" // Tambahkan ini
)

func main() {
	// 1. Koneksi ke Database
	config.ConnectDB()

	// 2. Jalankan Server
	r := routers.StartServer()
	
	r.Run(":" + os.Getenv("PORT"))
}