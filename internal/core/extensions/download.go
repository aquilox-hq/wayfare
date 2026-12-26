package extensions

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"wayfare/internal/core/fetch"
)

// maxProgram bounds what is unpacked, as a small archive can hold a huge file.
const maxProgram = 200 << 20

// Download fetches a file of a release, and returns it only if it is exactly
// the one that the app was built to know.
func Download(ctx context.Context, address string, file File) ([]byte, error) {
	data, err := fetch.Get(ctx, address, file.Size)
	if err != nil && !errors.Is(err, fetch.ErrTooLarge) {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if int64(len(data)) != file.Size || hex.EncodeToString(sum[:]) != file.SHA256 {
		return nil, errors.New("the download is not the file this version of Wayfare expects, so it was not installed")
	}
	return data, nil
}

// Unpack returns the program of a name from a downloaded archive: a .zip, or
// else a .tar.gz. Only that entry is read, and nothing is written, so a path in
// the archive cannot lead anywhere.
func Unpack(archive string, data []byte, program string) ([]byte, error) {
	found, err := open(archive, data, program)
	if err != nil {
		return nil, fmt.Errorf("unpack %s: %w", archive, err)
	}
	content, err := io.ReadAll(io.LimitReader(found, maxProgram+1))
	if err != nil {
		return nil, fmt.Errorf("unpack %s: %w", archive, err)
	}
	if len(content) > maxProgram {
		return nil, fmt.Errorf("unpack %s: %s is too large", archive, program)
	}
	return content, nil
}

func open(archive string, data []byte, program string) (io.Reader, error) {
	missing := fmt.Errorf("there is no %s in it", program)
	if strings.HasSuffix(archive, ".zip") {
		files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, f := range files.File {
			if f.Name == program && f.Mode().IsRegular() {
				return f.Open()
			}
		}
		return nil, missing
	}
	unzipped, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	files := tar.NewReader(unzipped)
	for {
		header, err := files.Next()
		if errors.Is(err, io.EOF) {
			return nil, missing
		}
		if err != nil {
			return nil, err
		}
		if header.Name == program && header.Typeflag == tar.TypeReg {
			return files, nil
		}
	}
}
