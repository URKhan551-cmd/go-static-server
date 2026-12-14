// MIME TYPE DETECTOR

package server

import (
  "strings"
  "path/filepath"
)

var mimeTypes = map[srting] string{
  ".html": "text/html",
    ".css":  "text/css",
    ".js":   "text/javascript",
    ".png":  "image/png",
}

func contentTypeFor(filePath string) string {
  ext := strings.ToLower(filepath.Ext(filePath))

  contentType, exists := mimeTypes[ext]
  if !exists {
    return "application/octet-stream"
  }
  return contentType
}


// What is a MIME type?
// The server sends bytes to the client.

// But how should the client interpret those bytes?

// For example:
// - HTML bytes should be interpreted as HTML.
// - CSS bytes should be interpreted as CSS.
// - PNG bytes should be interpreted as an image.
// The Content-Type header communicates that information.
// Content-Type: text/html
// Go map gives us key-value pairs
// We retrieve an entry with:
// contentType, exists := mimeTypes[ext]

// This is a special Go map lookup that returns two values:
// 1. The value associated with the key.
// 2. A boolean indicating whether the key exists.
// This distinction matters because a missing key returns the zero value for the map's value type.

// For map[string]string, that zero value is an empty string.
// We don't want to accidentally send an empty content type.
// So we use:
// if !exists {
//     return "application/octet-stream"
// }

// This is the generic media type for binary data.

// We also use:
// strings.ToLower(...)
// because file extensions should be treated case-insensitively in our mapping:

// index.html
// index.HTML
// index.Html

// All should resolve to the same MIME type.

// Go alternative: The standard library also provides mime.TypeByExtension. Our explicit map is useful here because it mirrors your original lesson and makes the mapping visible.
