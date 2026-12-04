package fetch

import (
	"webtyp.com/files"
	. "webtyp.com/fmt"
)

// Files reads the files a site serves (fonts, images) with an HTTP GET of their path. It is a files.Reader, so code
// that reads the disk on a server reads the same paths from the site in a browser Web Worker.
//
// ReadFile waits for the answer: call it from a goroutine or a Web Worker, never from the page's main thread.
//
//	tf, err := pdf.LoadDeclared(font.Declare("Roboto", "/fonts/"), fetch.Files{})
type Files struct{}

var _ files.Reader = Files{}

const (
	statusOK       = 200
	statusNotFound = 404
)

// fileAnswer is what one GET hands back to ReadFile.
type fileAnswer struct {
	data []byte
	err  error
}

// ReadFile GETs path. A 404 is exactly files.ErrNotExist; any other status but 200 is an error naming both.
func (Files) ReadFile(path string) ([]byte, error) {
	answer := make(chan fileAnswer, 1)
	Get(path).Send(func(resp *Response, err error) {
		switch {
		case err != nil:
			answer <- fileAnswer{err: err}
		case resp.Status == statusNotFound:
			answer <- fileAnswer{err: files.ErrNotExist}
		case resp.Status != statusOK:
			answer <- fileAnswer{err: Errf("fetch: GET %s answered status %d", path, resp.Status)}
		default:
			answer <- fileAnswer{data: resp.Body()}
		}
	})
	a := <-answer
	return a.data, a.err
}
