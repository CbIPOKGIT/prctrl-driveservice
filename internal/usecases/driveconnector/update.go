package driveconnector

import (
	"bytes"
	"errors"
	"net/http"

	"github.com/CbIPOKGIT/prctrl-driveservice/internal/entity"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
)

// UpdateFile - оновлює існуючий файл на Google Drive або створює новий, якщо файл не знайдено.
//
// Пошук існуючого файлу:
//   - Якщо в options.FileID вказано ID — перевіряється існування цього файлу (якщо 404 або у кошику — створюється новий).
//   - Інакше шукається перший не-видалений файл (не папка) за filename (у вказаній options.Parent або по всьому диску).
func UpdateFile(filename string, content []byte, options *UploadOptions) (*drive.File, error) {
	var fileID string
	if options != nil {
		fileID = options.FileID
	}

	if filename == "" && fileID == "" {
		return nil, errors.New(entity.ERROR_FILENAME_IS_EMPTY)
	}

	var parentID string
	parents := make([]string, 0)
	if options != nil && options.Parent != nil {
		options.Parent.IsDir = true

		parentEntity, err := FindOrCreateFolder(options.Parent)
		if err != nil {
			return nil, err
		}
		parentID = parentEntity.Id
		parents = []string{parentID}
	}

	service, err := NewService()
	if err != nil {
		return nil, err
	}

	var existingFileID string
	mediaFilename := filename

	if fileID != "" {
		existing, err := service.Files.Get(fileID).
			Fields("id, name, mimeType, trashed").
			Do()
		if err == nil {
			if !existing.Trashed && existing.MimeType != entity.MIME_TYPE_FOLDER {
				existingFileID = existing.Id
				if mediaFilename == "" {
					mediaFilename = existing.Name
				}
			}
		} else {
			var gErr *googleapi.Error
			if !errors.As(err, &gErr) || gErr.Code != http.StatusNotFound {
				return nil, err
			}
		}
	} else {
		searchFilter := &entity.DriveEntityFileInfo{
			Name:        filename,
			ParentId:    parentID,
			ExcludeDirs: true,
		}
		files, err := FindEntities(searchFilter)
		if err != nil {
			return nil, err
		}
		if len(files) > 0 {
			existingFileID = files[0].Id
		}
	}

	if existingFileID != "" {
		metadata := &drive.File{}
		if filename != "" {
			metadata.Name = filename
		}
		gOptions := buildMediaOptions(mediaFilename)
		return service.Files.Update(existingFileID, metadata).Media(bytes.NewReader(content), gOptions...).Do()
	}

	if filename == "" {
		return nil, errors.New(entity.ERROR_FILENAME_IS_EMPTY)
	}

	return createFile(service, filename, content, parents)
}
