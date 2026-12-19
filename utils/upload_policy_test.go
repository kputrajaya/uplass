package utils

import (
	"errors"
	"testing"
)

func TestValidateUpload(t *testing.T) {
	cases := []struct {
		name     string
		filename string
		content  []byte
		wantErr  error
	}{
		{name: "plain text asset", filename: "note.txt", content: []byte("hello")},
		{name: "png magic", filename: "pic.png", content: append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, make([]byte, 16)...)},
		{name: "active html content", filename: "pic.png", content: []byte("<!doctype html><script>alert(1)</script>"), wantErr: ErrUnsupportedFileType},
		{name: "xml content", filename: "pic.png", content: []byte("<?xml version=\"1.0\"?><root/>"), wantErr: ErrUnsupportedFileType},
		{name: "svg extension", filename: "evil.svg", content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), wantErr: ErrUnsupportedFileType},
		{name: "html extension", filename: "evil.html", content: []byte("hello"), wantErr: ErrUnsupportedFileType},
		{name: "javascript extension", filename: "evil.js", content: []byte("alert(1)"), wantErr: ErrUnsupportedFileType},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateUpload(fileHeader(t, tc.filename, tc.content))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateUpload() = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
