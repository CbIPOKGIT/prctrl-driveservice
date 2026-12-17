package dataconverter

import (
	"github.com/CbIPOKGIT/prctrl-driveservice/driveservice"
	"github.com/CbIPOKGIT/prctrl-driveservice/internal/entity"
	"google.golang.org/api/drive/v3"
)

func DriveFileToInfo(file *drive.File) *driveservice.FileInfo {
	if file == nil {
		return nil
	}

	var parentID string

	if len(file.Parents) > 0 {
		parentID = file.Parents[0]
	}
	return &driveservice.FileInfo{
		Id:       file.Id,
		Name:     file.Name,
		Size:     uint64(file.Size),
		IsDir:    file.MimeType == entity.MIME_TYPE_FOLDER,
		ParentId: parentID,
		Created:  file.CreatedTime,
		Modified: file.ModifiedTime,
	}
}

func DriveFilesToList(files []*drive.File) *driveservice.FilesInfo {
	list := make([]*driveservice.FileInfo, len(files))

	for i, file := range files {
		list[i] = DriveFileToInfo(file)
	}

	return &driveservice.FilesInfo{Files: list}
}

func DriveFileToEntity(file *drive.File) *entity.DriveEntityFileInfo {
	if file == nil {
		return nil
	}

	var parentID string
	if len(file.Parents) > 0 {
		parentID = file.Parents[0]
	}

	var size uint64
	if file.Size > 0 {
		size = uint64(file.Size)
	}

	return &entity.DriveEntityFileInfo{
		Fileid:   file.Id,
		Name:     file.Name,
		Size:     size,
		IsDir:    file.MimeType == entity.MIME_TYPE_FOLDER,
		ParentId: parentID,
		Created:  file.CreatedTime,
		Modified: file.ModifiedTime,
	}
}

func DriveFilesToEntityList(files []*drive.File) []*entity.DriveEntityFileInfo {
	list := make([]*entity.DriveEntityFileInfo, 0, len(files))

	for _, file := range files {
		if item := DriveFileToEntity(file); item != nil {
			list = append(list, item)
		}
	}

	return list
}
