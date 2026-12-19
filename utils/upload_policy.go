package utils

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
)

// ErrUnsupportedFileType rejects active web content and non-asset types
var ErrUnsupportedFileType = errors.New("unsupported file type")

var allowedUploadTypes = map[string]struct{}{
	"image/jpeg":               {},
	"image/png":                {},
	"image/gif":                {},
	"image/webp":               {},
	"image/avif":               {},
	"image/bmp":                {},
	"image/tiff":               {},
	"audio/aac":                {},
	"audio/mpeg":               {},
	"audio/mp4":                {},
	"audio/ogg":                {},
	"audio/wav":                {},
	"audio/webm":               {},
	"video/mp4":                {},
	"video/webm":               {},
	"video/ogg":                {},
	"application/pdf":          {},
	"application/zip":          {},
	"application/gzip":         {},
	"application/octet-stream": {},
	"text/plain":               {},
}

var inlineUploadTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/gif":  {},
	"image/webp": {},
	"image/avif": {},
	"image/bmp":  {},
	"image/tiff": {},
	"audio/aac":  {},
	"audio/mpeg": {},
	"audio/mp4":  {},
	"audio/ogg":  {},
	"audio/wav":  {},
	"audio/webm": {},
	"video/mp4":  {},
	"video/webm": {},
	"video/ogg":  {},
}

var blockedUploadExtensions = map[string]struct{}{
	".html":  {},
	".htm":   {},
	".xhtml": {},
	".xht":   {},
	".shtml": {},
	".mhtml": {},
	".mht":   {},
	".svg":   {},
	".svgz":  {},
	".xml":   {},
	".xsl":   {},
	".xslt":  {},
	".js":    {},
	".mjs":   {},
	".cjs":   {},
	".css":   {},
	".wasm":  {},
}

// ValidateUpload checks the filename and leading bytes before token claim
func ValidateUpload(fileHeader *multipart.FileHeader) error {
	if fileHeader == nil || blockedUploadExtension(fileHeader.Filename) {
		return ErrUnsupportedFileType
	}
	file, err := fileHeader.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return err
	}
	_, _, err = classifyUpload(fileHeader.Filename, head[:n])
	return err
}

func blockedUploadExtension(filename string) bool {
	_, blocked := blockedUploadExtensions[strings.ToLower(path.Ext(filename))]
	return blocked
}

func classifyUpload(filename string, head []byte) (string, string, error) {
	if blockedUploadExtension(filename) || len(head) == 0 {
		return "", "", ErrUnsupportedFileType
	}
	contentType := http.DetectContentType(head)
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "", "", ErrUnsupportedFileType
	}
	if _, allowed := allowedUploadTypes[mediaType]; !allowed {
		return "", "", ErrUnsupportedFileType
	}
	if _, inline := inlineUploadTypes[mediaType]; inline {
		return contentType, "", nil
	}
	disposition := fmt.Sprintf(`attachment; filename="%s"`, SafeFilename(filename))
	return contentType, disposition, nil
}
