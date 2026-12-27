// The rest of the package runtime. There is one goroutine, and memory is never given back
package runtime

const (
	GOOS     = "linux"
	GOARCH   = "amd64"
	Compiler = "gc"
)

var MemProfileRate int

func GOROOT() string                                               { return "go" }
func Version() string                                              { return "go1.5.4" }
func GC()                                                          {}
func NumCPU() int                                                  { return 1 }
func GOMAXPROCS(n int) int                                         { return 1 }
func Stack(buffer []byte, all bool) int                            { return 0 }
func Caller(skip int) (pc uintptr, file string, line int, ok bool) { return }
