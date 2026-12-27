// A program cannot start another one
package exec

import (
	"io"
	"syscall"
)

type Cmd struct {
	Path           string
	Args, Env      []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

func Command(name string, args ...string) *Cmd {
	return &Cmd{Path: name, Args: append([]string{name}, args...)}
}
func LookPath(name string) (string, error)     { return "", syscall.ENOENT }
func (c *Cmd) Run() error                      { return syscall.ENOSYS }
func (c *Cmd) CombinedOutput() ([]byte, error) { return nil, syscall.ENOSYS }
