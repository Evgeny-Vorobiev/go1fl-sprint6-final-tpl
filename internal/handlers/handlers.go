package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Evgeny-Vorobiev/go1fl-sprint6-final-tpl/internal/service"
)

// ServeHTML возвращает HTML-форму из файла index.html
func ServeHTML(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загрузку файла и его конвертацию
func UploadHandler(w http.ResponseWriter, r *http.Request) {

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("failed to get file from form: %v", err)
		http.Error(w, "failed to retrieve file", http.StatusInternalServerError)
		return
	}
	defer func() {
		closeErr := file.Close()
		if closeErr != nil {
			log.Printf("failed to close file: %v", closeErr)
		}
	}()

	// Читаем данные из файла
	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("failed to read file data: %v", err)
		http.Error(w, "failed to read uploaded file", http.StatusInternalServerError)
		return
	}

	input := string(data)

	// Конвертируем данные
	result, err := service.Convert(input)
	if err != nil {
		log.Printf("conversion failed: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Создаём безопасное имя для выходного файла
	timestamp := strings.ReplaceAll(time.Now().UTC().String(), ":", "_")
	timestamp = strings.ReplaceAll(timestamp, " ", "_") // заменяем пробел на подчёркивание
	ext := filepath.Ext(handler.Filename)
	outputFilename := timestamp + ext

	// Записываем результат в локальный файл
	err = os.WriteFile(outputFilename, []byte(result), 0755)
	if err != nil {
		log.Printf("failed to write output file: %v", err)
		http.Error(w, "failed to save result file", http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
