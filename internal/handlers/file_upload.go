package handlers

import (
	"chat_backend/pkg/logging"
	"fmt"
	"github.com/julienschmidt/httprouter"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	imagesDir = "./images"
)

type FileUploadHandler struct {
	logger *logging.Logger
}

func NewFileUploadHandler(logger *logging.Logger) *FileUploadHandler {
	return &FileUploadHandler{
		logger: logger,
	}
}

const (
	// Абсолютный путь к папке images на клиенте
	clientImagesDir = `C:\Users\Пользователь\Desktop\4 курс\Дипломная работа\frontend\src\images`
)

func (h *FileUploadHandler) Register(router *httprouter.Router) {
	h.logger.Info("Registering file upload handler")
	router.POST("/upload/image", h.UploadImage)
}

func (h *FileUploadHandler) UploadImage(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	file, header, err := r.FormFile("image")
	if err != nil {
		h.logger.Errorf("Error retrieving the file: %v", err)
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Create the images directory if it doesn't exist
	if _, err := os.Stat(imagesDir); os.IsNotExist(err) {
		err = os.Mkdir(imagesDir, 0755)
		if err != nil {
			h.logger.Errorf("Error creating images directory: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	// Generate a unique filename
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(header.Filename))
	filepath := filepath.Join(imagesDir, filename)

	// Create a new file in the images directory
	out, err := os.Create(filepath)
	if err != nil {
		h.logger.Errorf("Error creating the file on server: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	// Copy the uploaded file to the new file
	_, err = io.Copy(out, file)
	if err != nil {
		h.logger.Errorf("Error copying the file: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("/images/%s", filename)))
}
