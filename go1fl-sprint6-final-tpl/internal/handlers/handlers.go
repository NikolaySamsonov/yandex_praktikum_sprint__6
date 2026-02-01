package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

type Handlers struct {
	IndexPath string
}

func New(indexPath string) *Handlers {
	return &Handlers{IndexPath: indexPath}
}

func (h *Handlers) IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	wd, _ := os.Getwd()
	fmt.Println("WORKDIR:", wd, "INDEX:", h.IndexPath)
	data, err := os.ReadFile(h.IndexPath)
	if err != nil {
		http.Error(w, "internal error (Readindex)", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Handlers) UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "internal error (parse form)", http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "internal error (Head from file)", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	b, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "internal error (Read All)", http.StatusInternalServerError)
		return
	}

	converted, err := service.ConvertAuto(string(b))
	if err != nil {
		http.Error(w, "internal error (Convert)", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	outName := fmt.Sprintf("%s%s", time.Now().UTC().Format("20060102_150405"), ext)

	out, err := os.Create(outName)
	if err != nil {
		http.Error(w, "internal  (create)", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := out.WriteString(converted); err != nil {
		http.Error(w, "internal error (write string)", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(converted))
}
