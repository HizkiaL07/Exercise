package main

import (
	"fmt"
	"net/http"

	"file-upload-demo/handler"
)

func main() {
	// Daftarkan endpoint "/upload" menggunakan UploadHandler dari package handler
	http.HandleFunc("/upload", handler.UploadHandler)

	fmt.Println("Server is running on port 8081...")
	fmt.Println("Access http://localhost:8081/upload to upload files")

	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}
