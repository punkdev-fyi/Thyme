package eventlog

import (
	"io/fs"
	"os"
	"strings"
)

// ReasonWithoutPath is an error's text fit for the log: a file error's
// operation and the operating system's reason, with the paths removed, since
// a path under the user's profile carries their name (specification Part 5).
// Any wrapping context around the file error is kept, and every error of a
// joined one is treated alike.
func ReasonWithoutPath(failure error) string {
	reason := failure.Error()
	switch fileError := failure.(type) {
	case *fs.PathError:
		return fileError.Op + ": " + ReasonWithoutPath(fileError.Err)
	case *os.LinkError:
		return fileError.Op + ": " + ReasonWithoutPath(fileError.Err)
	case interface{ Unwrap() error }:
		if cause := fileError.Unwrap(); cause != nil {
			reason = strings.ReplaceAll(reason, cause.Error(), ReasonWithoutPath(cause))
		}
	case interface{ Unwrap() []error }:
		for _, cause := range fileError.Unwrap() {
			reason = strings.ReplaceAll(reason, cause.Error(), ReasonWithoutPath(cause))
		}
	}
	return reason
}
