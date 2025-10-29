package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

type FileData struct {
	Name string
	Path string
}

type PageData struct {
	Files []FileData
}

func main() {
	http.HandleFunc("/", fileListHandler)
	http.HandleFunc("/download/", downloadHandler)

	// ✅ Detect Railway’s dynamic PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("✅ Server running on port " + port + "...")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func fileListHandler(w http.ResponseWriter, r *http.Request) {
	var files []FileData

	err := filepath.Walk("./public", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(info.Name()) == ".exe" {
			relPath, _ := filepath.Rel("./public", path)
			files = append(files, FileData{
				Name: info.Name(),
				Path: "/download/" + relPath,
			})
		}
		return nil
	})

	if err != nil {
		http.Error(w, "Error reading files", http.StatusInternalServerError)
		return
	}

	tmpl := `<!DOCTYPE html>
    <html>
    <head>
        <meta charset="utf-8">
        <title>Available Downloads</title>
        <style>
            body { font-family: Arial; background: #f9f9f9; padding: 40px; color: #333; }
            h1 { color: #444; }
            a { text-decoration: none; color: #007bff; }
            a:hover { text-decoration: underline; }
            .container { max-width: 600px; margin: auto; background: white; padding: 20px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
            .file { margin: 10px 0; }
        </style>
    </head>
    <body>
        <div class="container">
            <h1>💻 Available Downloads</h1>
            {{range .Files}}
                <div class="file">
                    <strong>{{.Name}}</strong> — <a href="{{.Path}}">Download</a>
                </div>
            {{else}}
                <p>No .exe files found.</p>
            {{end}}
        </div>
    </body>
    </html>`

	t, err := template.New("page").Parse(tmpl)
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		return
	}
	if err := t.Execute(w, PageData{Files: files}); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	relPath := r.URL.Path[len("/download/"):]
	filePath := filepath.Join("public", relPath)

	file, err := os.Open(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	// Force download
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(filePath)))

	_, err = io.Copy(w, file)
	if err != nil {
		http.Error(w, "Error sending file", http.StatusInternalServerError)
	}
}
