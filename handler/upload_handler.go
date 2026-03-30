package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// UploadHandler handles the file upload requests
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		html := `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Upload File</title>
			<style>
				body { font-family: sans-serif; padding: 20px; }
				.container { max-width: 500px; margin: 0 auto; border: 1px solid #ccc; padding: 20px; border-radius: 8px; }
				h2 { text-align: center; }
				form { display: flex; flex-direction: column; gap: 15px; }
				input[type="submit"] { padding: 10px; background-color: #007bff; color: white; border: none; border-radius: 5px; cursor: pointer; }
				input[type="submit"]:hover { background-color: #0056b3; }
			</style>
		</head>
		<body>
			<div class="container">
				<h2>Upload a File</h2>
				<form enctype="multipart/form-data" action="/upload" method="post">
					<input type="file" name="myFile" required />
					<input type="submit" value="Upload" />
				</form>
			</div>
		</body>
		</html>
		`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
		return
	}

	if r.Method == "POST" {
		// Parse the multipart form, set max memory limit to 10 MB
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Retrieve the file from form data
		file, header, err := r.FormFile("myFile")
		if err != nil {
			http.Error(w, "Error retrieving the file", http.StatusBadRequest)
			return
		}
		defer file.Close()

		fmt.Printf("Uploaded File: %+v\n", header.Filename)
		fmt.Printf("File Size: %+v\n", header.Size)
		fmt.Printf("MIME Header: %+v\n", header.Header)

		// Create uploads directory if it doesn't exist
		uploadDir := "./uploads"
		if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
			http.Error(w, "Error creating upload directory", http.StatusInternalServerError)
			return
		}

		// Create a new file in the uploads directory
		dstPath := filepath.Join(uploadDir, header.Filename)
		dst, err := os.Create(dstPath)
		if err != nil {
			http.Error(w, "Error creating the file destination", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		// Copy the uploaded file to the destination file
		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Error saving the file", http.StatusInternalServerError)
			return
		}

		w.Write([]byte(fmt.Sprintf("Successfully Uploaded File: %s\n", header.Filename)))
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
