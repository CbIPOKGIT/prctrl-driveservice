package driveconnector

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/CbIPOKGIT/prctrl-driveservice/internal/entity"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
)

const listFilesFields = "nextPageToken, files(id, name, size, mimeType, parents, createdTime, modifiedTime)"

func FindEntities(filter *entity.DriveEntityFileInfo) ([]*drive.File, error) {
	if filter.IsEmpty() {
		return nil, errors.New(entity.ERROR_FILTERS_ARE_EMPTY)
	}

	service, err := NewService()
	if err != nil {
		return nil, err
	}

	if filter.NeedQueryParent() {
		if parent, err := GetFolderByName(filter.ParentName); err == nil {
			filter.ParentId = parent.Id
		} else {
			return nil, err
		}
	}

	if filter.Fileid != "" {
		if file, err := service.Files.Get(filter.Fileid).SupportsAllDrives(true).
			Fields("id, name, size, mimeType, parents, createdTime, modifiedTime, trashed").
			Do(); err == nil {
			if file.Trashed {
				return []*drive.File{}, nil
			}
			return []*drive.File{file}, nil
		} else {
			return nil, err
		}
	}

	if files, err := service.Files.List().Q(filter.ToQuery()).Do(); err == nil {
		return files.Files, nil
	} else {
		return nil, err
	}
}

func GetFileContent(id string) ([]byte, error) {
	service, err := NewService()
	if err != nil {
		return nil, err
	}

	res, err := service.Files.Get(id).Download()
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	return io.ReadAll(res.Body)
}

func GetFolderByName(name string) (*drive.File, error) {
	service, err := NewService()
	if err != nil {
		return nil, err
	}

	return getFolderByNameWithService(service, name)
}

func getFolderByNameWithService(service *drive.Service, name string) (*drive.File, error) {
	files, err := service.Files.List().
		Q(fmt.Sprintf("mimeType = '%s' and name = '%s' and trashed = false", entity.MIME_TYPE_FOLDER, entity.EscapeDriveQueryValue(name))).
		Do()

	if err != nil {
		return nil, err
	}

	if len(files.Files) == 0 {
		return nil, errors.New(entity.ERROR_FILE_NOT_FOUND)
	}

	return files.Files[0], nil
}

// ListFilesInDirectory - шукає директорію за Fileid або Name (опціонально в межах ParentId / ParentName)
// та повертає список прямих вкладених файлів (без піддиректорій).
func ListFilesInDirectory(filter *entity.DriveEntityFileInfo) ([]*drive.File, error) {
	if filter == nil || filter.IsEmptyIdent() {
		return nil, errors.New(entity.ERROR_FILTERS_ARE_EMPTY)
	}

	service, err := NewService()
	if err != nil {
		return nil, err
	}

	return listFilesInDirectoryWithService(service, filter)
}

func listFilesInDirectoryWithService(service *drive.Service, filter *entity.DriveEntityFileInfo) ([]*drive.File, error) {
	if filter == nil || filter.IsEmptyIdent() {
		return nil, errors.New(entity.ERROR_FILTERS_ARE_EMPTY)
	}

	dirID, err := resolveDirectoryID(service, filter)
	if err != nil {
		return nil, err
	}

	childrenFilter := &entity.DriveEntityFileInfo{
		ParentId:    dirID,
		ExcludeDirs: true,
	}

	result := make([]*drive.File, 0)
	pageToken := ""
	for {
		call := service.Files.List().
			Q(childrenFilter.ToQuery()).
			Fields(listFilesFields).
			PageSize(1000)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		resp, err := call.Do()
		if err != nil {
			return nil, err
		}

		result = append(result, resp.Files...)
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}

	return result, nil
}

func resolveDirectoryID(service *drive.Service, filter *entity.DriveEntityFileInfo) (string, error) {
	if filter.Fileid != "" {
		dir, err := service.Files.Get(filter.Fileid).
			Fields("id, name, mimeType, trashed").
			Do()
		if err != nil {
			var gErr *googleapi.Error
			if errors.As(err, &gErr) && gErr.Code == http.StatusNotFound {
				return "", errors.New(entity.ERROR_DIR_NOT_FOUND)
			}
			return "", err
		}
		if dir.Trashed {
			return "", errors.New(entity.ERROR_DIR_NOT_FOUND)
		}
		if dir.MimeType != entity.MIME_TYPE_FOLDER {
			return "", errors.New(entity.ERROR_NOT_A_DIRECTORY)
		}
		return dir.Id, nil
	}

	parentID := filter.ParentId
	if filter.NeedQueryParent() {
		parent, err := getFolderByNameWithService(service, filter.ParentName)
		if err != nil {
			if err.Error() == entity.ERROR_FILE_NOT_FOUND {
				return "", errors.New(entity.ERROR_DIR_NOT_FOUND)
			}
			return "", err
		}
		parentID = parent.Id
	}

	dirFilter := &entity.DriveEntityFileInfo{
		Name:     filter.Name,
		IsDir:    true,
		ParentId: parentID,
	}

	dirs, err := service.Files.List().
		Q(dirFilter.ToQuery()).
		Fields("files(id, name, mimeType)").
		PageSize(1).
		Do()
	if err != nil {
		return "", err
	}
	if len(dirs.Files) == 0 {
		return "", errors.New(entity.ERROR_DIR_NOT_FOUND)
	}

	return dirs.Files[0].Id, nil
}
