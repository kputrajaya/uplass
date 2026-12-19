package utils

import (
	"context"
	"crypto/rand"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path"
	"regexp"
	"strings"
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
	client, bucket := s3Target()
	filePath := prefix + SafeFilename(fileHeader.Filename)

	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Sniff the first block for the content type, then rewind and stream the
	// file: the whole upload must not be copied into memory a second time
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", err
	}
	contentType, disposition, err := classifyUpload(fileHeader.Filename, head[:n])
	if err != nil {
		return "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	input := &s3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(filePath),
		Body:          file,
		ContentLength: aws.Int64(fileHeader.Size),
		ContentType:   aws.String(contentType),
	}
	if disposition != "" {
		input.ContentDisposition = aws.String(disposition)
	}
	_, err = client.PutObject(ctx, input)
	if err != nil {
		return "", err
	}
	return filePath, nil
}

func s3Target() (*s3.Client, string) {
	bucket := os.Getenv("AWS_BUCKET")
	region := os.Getenv("AWS_REGION")
	accessKey := os.Getenv("AWS_ACCESS_KEY")
	secretKey := os.Getenv("AWS_SECRET_KEY")
	if bucket == "" || region == "" || accessKey == "" || secretKey == "" {
		log.Fatal("Invalid AWS settings")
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

	return client, bucket
}
