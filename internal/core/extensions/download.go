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
	"net/http"
	"strings"
	"time"
)

// maxProgram bounds what is unpacked, as a small archive can hold a huge file.
const maxProgram = 200 << 20

// maxSilence is how long a download waits for the server to send something. The
// whole of it has no limit, as a slow connection may need long.
const maxSilence = 30 * time.Second

var errSilent = errors.New("the download stopped, as the server sent nothing for too long")

// Download fetches a file of a release, and returns it only if it is exactly
// the one that the app was built to know.
func Download(ctx context.Context, address string, file File) ([]byte, error) {
	return download(ctx, address, file, maxSilence)
}

func download(ctx context.Context, address string, file File, silence time.Duration) ([]byte, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	timer := time.AfterFunc(silence, func() { cancel(errSilent) })
	defer timer.Stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil && errors.Is(context.Cause(ctx), errSilent) {
		return nil, errSilent
	}
	if err != nil {
		return nil, fmt.Errorf("could not reach the download: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the download is not there: the server answered %s", res.Status)
	}
	// One byte more than expected is enough to know that it is another file.
	body := &heard{from: res.Body, timer: timer, silence: silence}
	data, err := io.ReadAll(io.LimitReader(body, file.Size+1))
	if err != nil && errors.Is(context.Cause(ctx), errSilent) {
		return nil, errSilent
	}
	if err != nil {
		return nil, fmt.Errorf("the download stopped before its end: %w", err)
	}
	sum := sha256.Sum256(data)
	if int64(len(data)) != file.Size || hex.EncodeToString(sum[:]) != file.SHA256 {
		return nil, errors.New("the download is not the file this version of Wayfare expects, so it was not installed")
	}
	return data, nil
}

// heard starts the wait for the server again each time that some of the body
// arrives.
type heard struct {
	from    io.Reader
	timer   *time.Timer
	silence time.Duration
}

func (h *heard) Read(p []byte) (int, error) {
	n, err := h.from.Read(p)
	if n > 0 {
		h.timer.Reset(h.silence)
	}
	return n, err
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
