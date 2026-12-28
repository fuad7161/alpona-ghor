package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const maxUpload = 50 << 20 // 50 MB

// Allowed uploads, detected from the file's content rather than its name.
var mediaTypes = map[string]string{
	"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif", "video/mp4": ".mp4",
}

// Only these two folders of the bucket are public. Everything else in it stays private.
var publicKey = regexp.MustCompile(`^(products|site)(/[A-Za-z0-9][A-Za-z0-9._-]*)+$`)

func validMedia(v string) bool {
	return publicKey.MatchString(v) || (strings.HasPrefix(v, brand) && path.Clean(v) == v)
}

func newKey(folder, contentType string) string {
	return folder + "/" + strings.ToLower(rand.Text()) + mediaTypes[contentType]
}

// getMedia serves photos and video from Backblaze.
func (a *App) getMedia(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !publicKey.MatchString(key) {
		http.NotFound(w, r)
		return
	}
	f, err := a.files.Get(r.Context(), key)
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if r.Context().Err() != nil {
		return // the visitor left before it arrived
	}
	if err != nil {
		log.Printf("media %s: %v", key, err)
		http.Error(w, "could not load the file", http.StatusBadGateway)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", f.Type)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // names are never reused
	http.ServeContent(w, r, "", f.Modified, f)                             // also handles video seeking
}

// receive reads one uploaded file (form field "file") and stores it in a bucket folder.
func (a *App) receive(w http.ResponseWriter, r *http.Request, folder string) (key, contentType string, err error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+1<<20)
	file, header, err := r.FormFile("file")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) || (err == nil && header.Size > maxUpload) {
		return "", "", userError("The file is larger than 50 MB.")
	}
	if err != nil {
		return "", "", userError("No file was received. Please try again.")
	}
	defer file.Close()
	if contentType, err = detectType(file); err != nil {
		return "", "", err
	}
	key = newKey(folder, contentType)
	return key, contentType, a.files.Put(r.Context(), key, contentType, file, header.Size)
}

// removeFiles cleans up after the database has changed. A failure only leaves an unused file behind.
func (a *App) removeFiles(ctx context.Context, keys ...string) {
	for _, key := range keys {
		if !publicKey.MatchString(key) { // empty, or a built-in brand picture
			continue
		}
		if err := a.files.Delete(context.WithoutCancel(ctx), key); err != nil {
			log.Printf("could not delete %s: %v", key, err)
		}
	}
}

func detectType(f io.ReadSeeker) (string, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", userError("The file is empty or could not be read.")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	t := http.DetectContentType(head[:n])
	if mediaTypes[t] == "" {
		return "", userError("Only JPEG, PNG, WebP, GIF and MP4 files are allowed.")
	}
	return t, nil
}

// diskCache keeps a local copy of each file, so Backblaze is asked only once
// per file instead of on every page view. The folder can be emptied at any time.
type diskCache struct {
	Storage
	dir string
}

func (c diskCache) Get(ctx context.Context, key string) (*File, error) {
	name := filepath.Join(c.dir, filepath.FromSlash(key))
	if f, err := openCached(name); err == nil {
		return f, nil
	}
	src, err := c.Storage.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if err := saveCached(name, src); err != nil {
		if ctx.Err() == nil {
			log.Printf("media cache: %v", err) // still works, just slower
		}
		if _, err := src.Seek(0, io.SeekStart); err != nil {
			src.Close()
			return nil, err
		}
		return src, nil
	}
	src.Close()
	return openCached(name)
}

func (c diskCache) Delete(ctx context.Context, key string) error {
	os.Remove(filepath.Join(c.dir, filepath.FromSlash(key)))
	return c.Storage.Delete(ctx, key)
}

func openCached(name string) (*File, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil && info.IsDir() {
		err = fmt.Errorf("%s is a folder", name)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	t, err := detectType(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &File{f, t, info.ModTime()}, nil
}

// saveCached writes to a temporary name first, so a half-finished download is never served.
func saveCached(name string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(name), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, r)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}
