package main

import "bioskop-api/config"
import "bioskop-api/routers"

func main() {
	// 1. Koneksi ke Database
	config.ConnectDB()

	// 2. Jalankan Server
	r := routers.StartServer()
	r.Run(":8080")
}