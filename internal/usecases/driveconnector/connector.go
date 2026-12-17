package driveconnector

import (
	"context"
	"os"
	"strings"
	"sync"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

var (
	driveServiceOnce sync.Once
	driveService     *drive.Service
	driveServiceErr  error
)

func NewService() (*drive.Service, error) {
	driveServiceOnce.Do(func() {
		driveService, driveServiceErr = drive.NewService(
			context.Background(),
			option.WithCredentialsJSON([]byte(os.Getenv("SERVICE_TOKEN"))),
		)
	})

	return driveService, driveServiceErr
}

func getMimeTypeFromExtension(filename string) string {
	switch {
	case strings.Contains(filename, ".xlsx"):
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	default:
		return ""
	}
}

func buildMediaOptions(filename string) []googleapi.MediaOption {
	gOptions := make([]googleapi.MediaOption, 0, 1)
	if ct := getMimeTypeFromExtension(filename); ct != "" {
		gOptions = append(gOptions, googleapi.ContentType(ct))
	}
	return gOptions
}
