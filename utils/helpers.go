package utils

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost     = 12
	filenameMaxLen = 100
	extMaxLen      = 25
)

var filenameUnsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// The extension decides the stored Content-Type; the bytes are not inspected.
var allowedExtensions = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".heic": "image/heic",
	".svg":  "image/svg+xml",
	".mp4":  "video/mp4",
	".webm": "video/webm",
	".mp3":  "audio/mpeg",
	".ogg":  "audio/ogg",
	".wav":  "audio/wav",
	".txt":  "text/plain; charset=utf-8",
	".md":   "text/markdown; charset=utf-8",
	".yaml": "application/yaml; charset=utf-8",
	".yml":  "application/yaml; charset=utf-8",
	".toml": "text/plain; charset=utf-8",
	".json": "application/json; charset=utf-8",
	".csv":  "text/csv; charset=utf-8",
	".ini":  "text/plain; charset=utf-8",
	".conf": "text/plain; charset=utf-8",
	".log":  "text/plain; charset=utf-8",
	".xml":  "text/plain; charset=utf-8",
	".pdf":  "application/pdf",
}

// ErrUnsupportedType is returned for files that must not be stored.
var ErrUnsupportedType = errors.New("unsupported file type")

func DetectContentType(name string) (string, error) {
	ext := strings.ToLower(path.Ext(name))
	contentType, ok := allowedExtensions[ext]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedType, ext)
	}
	return contentType, nil
}

// HashSecret is bcrypt, salt embedded in the hash
func HashSecret(secret string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(secret), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// VerifySecret accepts only bcrypt hashes; anything else returns false
func VerifySecret(stored, candidate string) bool {
	return bcrypt.CompareHashAndPassword([]byte(stored), []byte(candidate)) == nil
}

// RandomString concatenates crypto/rand.Text() chunks: unbiased base32, may split a chunk
func RandomString(length uint) string {
	var out strings.Builder
	for uint(out.Len()) < length {
		out.WriteString(rand.Text())
	}
	return out.String()[:length]
}

// SafeFilename keeps the last component, replaces unsafe chars, and caps the length
func SafeFilename(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Trim(filenameUnsafeChars.ReplaceAllString(name, "_"), ".")
	if name == "" {
		return "file"
	}

	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if len(stem) > filenameMaxLen {
		stem = stem[:filenameMaxLen]
	}
	stem = strings.Trim(stem, ".")
	if len(ext) > extMaxLen {
		ext = ""
	}
	return stem + ext
}

// UploadToS3 returns the stored path; build URLs from it, not from the request
func UploadToS3(fileHeader *multipart.FileHeader, prefix string) (string, error) {
	target, err := loadS3()
	if err != nil {
		return "", err
	}
	filePath := prefix + SafeFilename(fileHeader.Filename)

	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	contentType, err := DetectContentType(fileHeader.Filename)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err = target.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(target.bucket),
		Key:           aws.String(filePath),
		Body:          file,
		ContentLength: aws.Int64(fileHeader.Size),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return "", err
	}
	return filePath, nil
}

type s3Target struct {
	client *s3.Client
	bucket string
}

// Built once per process: constructing the client and its credential provider
// per upload wastes work, and a config fault must fail the request rather than
// kill the process.
func newS3Target() (s3Target, error) {
	bucket, region := os.Getenv("AWS_BUCKET"), os.Getenv("AWS_REGION")
	accessKey, secretKey := os.Getenv("AWS_ACCESS_KEY"), os.Getenv("AWS_SECRET_KEY")
	if bucket == "" || region == "" || accessKey == "" || secretKey == "" {
		return s3Target{}, errors.New("invalid AWS settings")
	}

	client := s3.NewFromConfig(aws.Config{
		Region:      region,
		Credentials: credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
	}, func(o *s3.Options) {
		if endpoint := os.Getenv("AWS_ENDPOINT"); endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	})

	return s3Target{client: client, bucket: bucket}, nil
}

var loadS3 = sync.OnceValues(newS3Target)
