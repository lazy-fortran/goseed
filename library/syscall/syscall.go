// A program has no operating system around it, only the archive of the package os
package syscall

type Errno int

const (
	ENOENT Errno = 2
	EBADF  Errno = 9
	EEXIST Errno = 17
	EINVAL Errno = 22
	ENOSYS Errno = 38
)

func (e Errno) Error() string {
	switch e {
	case ENOENT:
		return "no such file or directory"
	case EBADF:
		return "bad file descriptor"
	case EEXIST:
		return "file exists"
	case EINVAL:
		return "invalid argument"
	}
	return "function not implemented"
}

func Getenv(name string) (value string, found bool) { return "", false }
