package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"testing/fstest"
)

func TestBrowserFileAPI(t *testing.T) {
	handler := webHandler(fstest.MapFS{
		"index.html":                  {Data: []byte("game")},
		"noname.js":                   {Data: []byte("hello")},
		"extension/demo/extension.js": {},
		"extension/readme.txt":        {},
		"extension/_hidden":           {},
	})

	for _, tc := range []struct {
		path string
		data any
	}{
		{"/checkFile?fileName=noname.js", "file"},
		{"/checkFile?fileName=extension/", "directory"},
		{"/checkFile?fileName=noname.config.txt", nil},
		{"/getFileList?dir=extension/", map[string]any{
			"folders": []any{"demo"},
			"files":   []any{"readme.txt"},
		}},
		{"/readFile?fileName=noname.js", "aGVsbG8="},
	} {
		t.Run(tc.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.path, nil))
			var result struct {
				Success bool
				Data    any
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusOK || !result.Success || !reflect.DeepEqual(result.Data, tc.data) {
				t.Fatalf("got HTTP %d %s, want data %#v", recorder.Code, recorder.Body.String(), tc.data)
			}
		})
	}
}

func TestWebServing(t *testing.T) {
	handler := webHandler(fstest.MapFS{
		"index.html":        {Data: []byte("game")},
		"extension/info.js": {},
	})
	for _, tc := range []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/extension/", http.StatusNotFound},
		{http.MethodGet, "/readFile?fileName=../outside", http.StatusNotFound},
		{http.MethodGet, "/removeFile?fileName=index.html", http.StatusNotFound},
		{http.MethodPost, "/writeFile", http.StatusMethodNotAllowed},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		if recorder.Code != tc.status {
			t.Errorf("%s %s got HTTP %d, want %d", tc.method, tc.path, recorder.Code, tc.status)
		}
	}
}
