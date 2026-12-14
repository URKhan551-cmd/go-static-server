// here we need to translate a URL to filepath.
// Node.js =  const fullPath = path.join("public", url);
// in Go =  filepath.Join(root, relative)
// simply joining a string is not enough for server GET /../../etc/passwd
// If we don't validate paths, a malicious client may attempt to access files outside the public directory.
// This is called path traversal.


package server 

import (
	"fmt"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type staticHandler struct {
	root       string
	notFound   []byte
}

func newStaticHandler(publicDir string) (*staticHandler, error){
	root, err := filepath.Abs(publicDir)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(root)
	if !info.isDir() {
		return nil, errors.New("public path is not a directory")
	}

	notFound, err := os.ReadFile(filepath.join(root, "404.html"))
	if err != nil {
		return nil, err
	}

	return &staticHandler{
		root: root,
		notFound: notFound,
	}, nil
}


func (h *staticHandler) resolvePath(urlPath string) (string, error){
	if urlPath == "/" {
		urlPath = "/index.html"
	}

	cleanPath := path.Clean("/" + urlPath)
	relativePath := strings.TrimPrefix(cleanPath, "/")

	filePath := filepath.Join(
		h.root, 
		filepath.FromSlash(relativePath),
	)

	relativeToRoot, err := filepath.Rel(h.root, filePath)
	if err != nil {
		return "", err
	}

	if relativeToRoot == ".." || strings.HasPrefix(relativeToRoot, ".."+string(filepath.Seperator),){
		return "", errors.New("path escapes public directory")
	}

	return filePath, nil
}
// os.Stat()  retrieve filesystem metadata about path.
// path exist / regular file or directory / permission / file size / modification time.

// path from go internals = Slash seperated path such as URLs path
// path/filepath = OS filesystem path.

// An HTTP URL uses forward slash   /products
// a filesystem path can differ by OS  that why we use  path.clean(..)
// for the URL   filepath.Join(..) for actual filesystem.

// the distinction is important when we are working on cross platfprm software file system 

// relativeRoot or filepath.rel has been calculating the relative path from root directory to the requested path or file.
// if that hass ben seen outside of root dirctory ".."  prefix mean if its start from dots it means it is outside of root NOT GOOD.
// THIS BLOCK ORDINARY DIRECTORY TRAVERSAL

// For a production file server, we would use a filesystem-opening strategy that enforces the root boundary, including symlink handling. 
// We'll examine that separately rather than pretending a lexical path check solves every filesystem security problem.

func readFile(filePath string) ([]byte, error){
	return os.ReadFile(filePath)
}
// Why wrap os.ReadFile in another function?
// For now, it gives us a clear boundary between HTTP handling and file access. Later, we can change this function to use streaming, 
// file handles, or another filesystem abstraction without redesigning the handler.
// You could also call os.ReadFile directly in ServeHTTP. The wrapper is a design choice, not a requirement.

