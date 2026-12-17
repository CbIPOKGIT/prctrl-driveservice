package driveconnector

import (
	"bytes"
	"errors"

	"github.com/CbIPOKGIT/prctrl-driveservice/internal/entity"
	"google.golang.org/api/drive/v3"
)

// UploadOptions - додаткові параметри завантаження/оновлення файлу.
//
// Parent - батьківська папка. Якщо пусто - файл завантажується в корінь.
// Share - чи потрібно відкрити доступ до файлу.
// FileID - опціональний ID існуючого файлу (для UpdateFile).
type UploadOptions struct {
	Parent *entity.DriveEntityFileInfo
	Share  bool
	FileID string
}

// UploadFile - завантажуємо файл на Google Drive.
//
// filename - назва файлу,
// content - вміст файлу.
// options - параметри завантаження.
func UploadFile(filename string, content []byte, options *UploadOptions) (*drive.File, error) {
	if filename == "" {
		return nil, errors.New(entity.ERROR_FILENAME_IS_EMPTY)
	}
	parents := make([]string, 0)

	if options != nil && options.Parent != nil {

		// На всякий випадок вказуємо в parent що це папка.
		options.Parent.IsDir = true

		// Шукаємо або створюємо папку.
		parentEntity, err := FindOrCreateFolder(options.Parent)
		if err != nil {
			return nil, err
		}
		parents = []string{parentEntity.Id}
	}

	service, err := NewService()
	if err != nil {
		return nil, err
	}

	return createFile(service, filename, content, parents)
}

func createFile(service *drive.Service, filename string, content []byte, parents []string) (*drive.File, error) {
	file := &drive.File{
		Name:    filename,
		Parents: parents,
	}

	gOptions := buildMediaOptions(filename)
	return service.Files.Create(file).Media(bytes.NewReader(content), gOptions...).Do()
}

// CreateFolder - створюємо папку на Google Drive.
func CreateFolder(data *entity.DriveEntityFileInfo) (*drive.File, error) {
	service, err := NewService()
	if err != nil {
		return nil, err
	}

	file := &drive.File{
		Name:     data.Name,
		MimeType: entity.MIME_TYPE_FOLDER,
	}

	return service.Files.Create(file).Do()
}

// FindOrCreateFolder - шукаємо або створюємо папку на Google Drive.
func FindOrCreateFolder(data *entity.DriveEntityFileInfo) (*drive.File, error) {
	files, err := FindEntities(data)
	if err != nil {
		return nil, err
	}

	if len(files) > 0 {
		return files[0], nil
	}

	return CreateFolder(data)
}
