// Go provides net/http/httptest for testing HTTP handlers without starting a real network server.
package server

import (
  "net/http"
  "net/http/httptest"
  "testing"
  "os"
  "path/filepath"
)

func TestStaticHandler(t *testing.T){
  root := t.TempDir()
  // files whwre we can test our implementation of func
  files := map[string] string{  
    "index.html":    "<h1>Home</h1>",
        "products.html": "<h1>Products</h1>",
        "404.html":      "<h1>Not Found</h1>",
        "style.css":     "body { margin: 0; }",
  }

  for name, content := range files {
    filepath := filepath.Join(root, name)

    if err := os.WriteFile(filePath, []byte(content), 0644,); err != nil {
      t.Fatal(err)
    }
  }
  // out of loop 
 handler, err := newStaticHandler(root)

  if err != nil {
    t.Fatal(err)
  }

  // array of structCases whee we have an objects
  testCases := []struct {
     name           string
        method         string
        path           string
        expectedStatus int
        expectedType   string
        expectedBody   string
  } {
    {
            name:           "root serves index",
            method:         http.MethodGet,
            path:           "/",
            expectedStatus: http.StatusOK,
            expectedType:   "text/html",
            expectedBody:   "<h1>Home</h1>",
        },
        {
            name:           "products page",
            method:         http.MethodGet,
            path:           "/products.html",
            expectedStatus: http.StatusOK,
            expectedType:   "text/html",
            expectedBody:   "<h1>Products</h1>",
        },
        {
            name:           "CSS file",
            method:         http.MethodGet,
            path:           "/style.css",
            expectedStatus: http.StatusOK,
            expectedType:   "text/css",
            expectedBody:   "body { margin: 0; }",
        },
        {
            name:           "missing page",
            method:         http.MethodGet,
            path:           "/missing.html",
            expectedStatus: http.StatusNotFound,
            expectedType:   "text/html",
            expectedBody:   "<h1>Not Found</h1>",
        },
        {
            name:           "unsupported method",
            method:         http.MethodPost,
            path:           "/",
            expectedStatus: http.StatusMethodNotAllowed,
            expectedType:   "text/plain; charset=utf-8",
            expectedBody:   "method not allowed",
        },
  }

  for _, tc := range testCases {
    t.run(tc.name, func(t *testing.T)){
      request := httptest.NewRequest( tc.method, tc.path, nil )

      recorder := httptest.NewRecorder()

      handler.ServeHTTP(recorder, request)

      response := recorder.Result()
      defer response.Body.Close()

      if response.StatusCode != tc.expectedStatus {
                t.Errorf(
                    "status = %d; want %d",
                    response.StatusCode,
                    tc.expectedStatus,
                )
            }

      if got := response.Header.Get("Content-Type"); got != tc.expectedType {
                t.Errorf(
                    "Content-Type = %q; want %q",
                    got,
                    tc.expectedType,
                )
            }
      
 if tc.method != http.MethodHead &&
                !contains(body, tc.expectedBody) {
                t.Errorf(
                    "body = %q; want it to contain %q",
                    body,
                    tc.expectedBody,
                )
            }
    })
  }
}


func TestHeadDoesNotReturnBody(t *testing.T) {
    root := t.TempDir()

    if err := os.WriteFile(
        filepath.Join(root, "index.html"),
        []byte("<h1>Home</h1>"),
        0644,
    ); err != nil {
        t.Fatal(err)
    }

    if err := os.WriteFile(
        filepath.Join(root, "404.html"),
        []byte("<h1>Not Found</h1>"),
        0644,
    ); err != nil {
        t.Fatal(err)
    }

    handler, err := newStaticHandler(root)
    if err != nil {
        t.Fatal(err)
    }

    request := httptest.NewRequest(http.MethodHead, "/", nil)
    recorder := httptest.NewRecorder()

    handler.ServeHTTP(recorder, request)

    if recorder.Code != http.StatusOK {
        t.Fatalf("status = %d; want %d", recorder.Code, http.StatusOK)
    }

    if recorder.Body.Len() != 0 {
        t.Errorf("HEAD response contained a body: %q", recorder.Body.String())
    }
}

func contains(value, substring string) bool {
    return len(value) >= len(substring) &&
        (value == substring ||
            len(substring) == 0 ||
            findSubstring(value, substring))
}

func findSubstring(value, substring string) bool {
    for i := 0; i+len(substring) <= len(value); i++ {
        if value[i:i+len(substring)] == substring {
            return true
        }
    }

    return false
}

