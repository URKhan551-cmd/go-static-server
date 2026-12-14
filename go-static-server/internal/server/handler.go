package server  

import (
  "io/fs"
  "net/http"
  "strconv"
  "errors"
)

func (h *staticHandler) ServerHTTP(w http.ResposneWriter, r *http.Request){
  // just acccpet GET and HEAD request.
  if r.Method != http.MethodGet && r.Method != http.MethodHead {
    w.Header().Set("Allow", "GET, HEAD")
      http.Error(w, "Methods Not Allowed", http.StatusMethodNotAllowed)

      return
  }

  // convert the URL path to fileSystem Path
  filePath, err := h.resolvePath(r.URL.Path)
    if err != nil {
     h.writeNotFound(w, r)
    return 
    }

    // read the requested fiel path
    data, err := readFile(filePath)
    if err != nil {
     if errors.Is(err, fs.ErrNotExist){
       h.writeNotFound(w, r)
         return 
     }
  
    http.Error(w, "Internal Server Error", http.StatusInternalServerError)
      return 
    }

// Determine the response media tyep
contentType := contentTypeFor(filePath)

  w.Header().Set("Content-Type": contentType)
  w.Header().Set("Content-Length", strconv.Itoa(len(data)))
  w.Header().Set("X-Content-Type-Options", "nosniff")

  w.WriteHeader(http.StatusOK)

  // HEAD request returns a header of res not a body
  if r.Method == http.MethodHead {
  return
  }

_, _ = w.Write(data)
}


  
func (h *staticHandler) WriteNotFound( w http.ResponseWriter, r *http.Request){
  w.Header().Set("Content-Type", "text/html")
  w.Header().Set("Content-Length", strconv.Itoa(len(h.notFound)))
  w.Header().Set("X-Content-Type-Options", "nosniff")

  w.WriteHeader(http.StatusNotFound)

  if r.Method == http.MethodHead {
    return
  }

  _, _ = w.Write(h.notFound)
  
}
