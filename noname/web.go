package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	root, err := os.OpenRoot("/srv/noname")
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()

	server := &http.Server{
		Addr:              ":8080",
		Handler:           webHandler(root.FS()),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}
	log.Fatal(server.ListenAndServe())
}

type assets struct {
	files fs.FS
}

func webHandler(files fs.FS) http.Handler {
	game := assets{files: files}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /checkFile", game.checkFile)
	mux.HandleFunc("GET /getFileList", game.listFiles)
	mux.HandleFunc("GET /readFile", game.readFile)
	mux.HandleFunc("GET /", game.serveAsset)
	return mux
}

func (a assets) serveAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" || strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	http.ServeFileFS(w, r, a.files, name)
}

func (a assets) checkFile(w http.ResponseWriter, r *http.Request) {
	name := assetPath(r.URL.Query().Get("fileName"))
	info, err := fs.Stat(a.files, name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		writeResult(w, http.StatusOK, nil)
	case err != nil:
		writeResult(w, http.StatusBadRequest, nil)
	case info.IsDir():
		writeResult(w, http.StatusOK, "directory")
	case info.Mode().IsRegular():
		writeResult(w, http.StatusOK, "file")
	default:
		writeResult(w, http.StatusOK, nil)
	}
}

func (a assets) listFiles(w http.ResponseWriter, r *http.Request) {
	entries, err := fs.ReadDir(a.files, assetPath(r.URL.Query().Get("dir")))
	if err != nil {
		writeResult(w, http.StatusNotFound, nil)
		return
	}

	folders := []string{}
	files := []string{}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		switch {
		case entry.IsDir():
			folders = append(folders, name)
		case entry.Type().IsRegular():
			files = append(files, name)
		}
	}

	writeResult(w, http.StatusOK, map[string][]string{"folders": folders, "files": files})
}

func (a assets) readFile(w http.ResponseWriter, r *http.Request) {
	file, err := a.files.Open(assetPath(r.URL.Query().Get("fileName")))
	if err != nil {
		writeResult(w, http.StatusNotFound, nil)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		writeResult(w, http.StatusNotFound, nil)
		return
	}

	// Noname's browser adapter accepts base64. Stream it without buffering the asset.
	w.Header().Set("Content-Type", "application/json")
	if _, err := io.WriteString(w, `{"success":true,"code":200,"data":"`); err != nil {
		return
	}
	encoder := base64.NewEncoder(base64.StdEncoding, w)
	if _, err := io.Copy(encoder, file); err != nil {
		return
	}
	if err := encoder.Close(); err == nil {
		_, _ = io.WriteString(w, "\"}\n")
	}
}

func assetPath(name string) string {
	name = strings.TrimSuffix(strings.TrimPrefix(name, "./"), "/")
	if name == "" {
		return "."
	}
	return name
}

func writeResult(w http.ResponseWriter, code int, data any) {
	result := struct {
		Success  bool   `json:"success"`
		Code     int    `json:"code"`
		Data     any    `json:"data"`
		ErrorMsg string `json:"errorMsg,omitempty"`
	}{Success: code == http.StatusOK, Code: code, Data: data}
	if !result.Success {
		result.ErrorMsg = http.StatusText(code)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(result)
}
