// Files exist in memory only. If the input of the program is an archive in the tar format, its first file holds the arguments,
// separated by blanks or line ends, behind environment variables as NAME=VALUE, and the others are the files that the program finds. Its output is then an archive of all files
// that it wrote, "-" being the standard output. Any other input is the standard input, and the standard output is the output.
package os

import (
	"errors"
	"io"
	"memory"
	"syscall"
	"time"
)

const (
	O_RDONLY = 0
	O_WRONLY = 1
	O_RDWR   = 2
	O_CREATE = 0x40
	O_EXCL   = 0x80
	O_TRUNC  = 0x200
	O_APPEND = 0x400

	SEEK_SET = 0
	SEEK_CUR = 1
	SEEK_END = 2

	PathSeparator     = '/'
	PathListSeparator = ':'
	DevNull           = "/dev/null"
)

func IsPathSeparator(c uint8) bool { return c == '/' }

// ------ Errors

var (
	ErrInvalid    = errors.New("invalid argument")
	ErrPermission = errors.New("permission denied")
	ErrExist      = errors.New("file already exists")
	ErrNotExist   = errors.New("file does not exist")
)

type PathError struct {
	Op, Path string
	Err      error
}

func (e *PathError) Error() string { return e.Op + " " + e.Path + ": " + e.Err.Error() }

func cause(err error) error {
	if e, ok := err.(*PathError); ok {
		return e.Err
	}
	return err
}

func IsNotExist(err error) bool {
	err = cause(err)
	return err == ErrNotExist || err == syscall.ENOENT
}

func IsExist(err error) bool {
	err = cause(err)
	return err == ErrExist || err == syscall.EEXIST
}

func IsPermission(err error) bool { return cause(err) == ErrPermission }

// ------ The files

type entry struct {
	name     string
	bytes    []byte
	isChange bool // belongs to the output
	isFolder bool
}

var entries = map[string]*entry{}
var names []string // in the order in which they came
var Args = []string{"program"}
var isArchive bool

func plain(name string) string { // without ., .. and double /
	result := ""
	for i := 0; i < len(name); {
		if name[i] == '/' {
			if i == 0 {
				result = "/"
			}
			i++
			continue
		}
		start := i
		for i < len(name) && name[i] != '/' {
			i++
		}
		part := name[start:i]
		if part == "." {
			continue
		}
		if part == ".." && result != "" && result != "/" {
			n := len(result)
			for n > 0 && result[n-1] != '/' {
				n--
			}
			if n > 1 {
				n--
			}
			result = result[:n]
			continue
		}
		if result != "" && result != "/" {
			result += "/"
		}
		result += part
	}
	return result
}

func enter(name string, bytes []byte) *entry {
	e := &entry{name: name, bytes: bytes}
	if entries[name] == nil {
		names = append(names, name)
	}
	entries[name] = e
	return e
}

func isFolder(name string) bool { // some file stands below it
	if name == "" || name == "/" {
		return true
	}
	for _, other := range names {
		if len(other) > len(name) && other[len(name)] == '/' && other[:len(name)] == name && entries[other] != nil {
			return true
		}
	}
	return false
}

func textAt(b []byte, most int) string {
	n := 0
	for n < most && b[n] != 0 {
		n++
	}
	return string(b[:n])
}

func words(b []byte) []string {
	var result []string
	start := 0
	for i := 0; i <= len(b); i++ {
		if i == len(b) || b[i] == ' ' || b[i] == '\n' {
			if i > start {
				result = append(result, string(b[start:i]))
			}
			start = i + 1
		}
	}
	return result
}

func init() {
	memory.End = Exit
	var input []byte
	for {
		c := get_byte()
		if c < 0 {
			break
		}
		input = append(input, byte(c))
	}
	Stdin.of = &entry{bytes: input}
	Stdout.of = &entry{name: "-", isChange: true}
	if len(input) < 512 || string(input[257:262]) != "ustar" {
		return
	}
	isArchive = true
	Stdin.of = &entry{}
	Args = nil
	for at := 0; at+512 <= len(input) && input[at] != 0; {
		length := 0
		for _, c := range input[at+124 : at+136] {
			if c >= '0' && c <= '7' {
				length = 8*length + int(c-'0')
			}
		}
		kind := input[at+156]
		name := textAt(input[at:], 100)
		if folders := textAt(input[at+345:], 155); folders != "" {
			name = folders + "/" + name
		}
		at += 512
		if kind == '0' || kind == 0 {
			bytes := input[at : at+length : at+length]
			if Args == nil {
				Args = words(bytes)
				for len(Args) > 1 && setVariable(Args[0]) {
					Args = Args[1:]
				}
			} else {
				enter(plain(name), bytes)
			}
		}
		if kind != '5' {
			at += (length + 511) &^ 511
		}
	}
}

var variables = map[string]string{}

func setVariable(word string) bool {
	for i := range word {
		if word[i] == '=' {
			variables[word[:i]] = word[i+1:]
			return true
		}
	}
	return false
}

func Getenv(name string) string { return variables[name] }

func Getwd() (string, error) {
	if folder := variables["PWD"]; folder != "" {
		return folder, nil
	}
	return "/", nil
}

func writeAll(b []byte) {
	for _, c := range b {
		put_byte(int(c))
	}
}

func octal(b []byte, n int) {
	for i := len(b) - 1; i >= 0; i-- {
		b[i] = byte('0' + n&7)
		n >>= 3
	}
}

func writeEntry(e *entry) {
	head := make([]byte, 512)
	name := e.name
	if len(name) > 100 { // the first folders stand apart
		i := len(name) - 101
		for name[i] != '/' {
			i++
		}
		copy(head[345:], name[:i])
		name = name[i+1:]
	}
	copy(head, name)
	octal(head[100:107], 0644)
	octal(head[108:115], 0)
	octal(head[116:123], 0)
	octal(head[124:135], len(e.bytes))
	octal(head[136:147], 0)
	head[156] = '0'
	copy(head[257:], "ustar\x0000")
	copy(head[148:], "        ")
	sum := 0
	for _, c := range head {
		sum += int(c)
	}
	octal(head[148:154], sum)
	head[154] = 0
	writeAll(head)
	writeAll(e.bytes)
	writeAll(make([]byte, -len(e.bytes)&511))
}

func Exit(status int) {
	if isArchive {
		writeEntry(Stdout.of)
		for _, name := range names {
			if e := entries[name]; e != nil && e.isChange && !e.isFolder {
				writeEntry(e)
			}
		}
		writeAll(make([]byte, 1024))
	}
	stop(status)
}

// ------ Files

type File struct {
	of       *entry
	name     string
	place    int
	flag     int
	isClosed bool
}

var (
	Stdin  = &File{name: "/dev/stdin"}
	Stdout = &File{name: "/dev/stdout", flag: O_WRONLY}
	Stderr = &File{name: "/dev/stderr", flag: O_WRONLY}
)

func OpenFile(name string, flag int, mode FileMode) (*File, error) {
	path := plain(name)
	e := entries[path]
	if e == nil && flag&O_CREATE == 0 && !isFolder(path) || path == "" {
		return nil, &PathError{"open", name, syscall.ENOENT}
	}
	if e != nil && flag&O_CREATE != 0 && flag&O_EXCL != 0 {
		return nil, &PathError{"open", name, syscall.EEXIST}
	}
	if e == nil {
		if flag&O_CREATE == 0 {
			e = &entry{name: path, isFolder: true}
		} else {
			e = enter(path, nil)
			e.isChange = true
		}
	}
	if flag&O_TRUNC != 0 {
		e.bytes = nil
		e.isChange = true
	}
	return &File{of: e, name: name, flag: flag}, nil
}

func Open(name string) (*File, error)   { return OpenFile(name, O_RDONLY, 0) }
func Create(name string) (*File, error) { return OpenFile(name, O_RDWR|O_CREATE|O_TRUNC, 0666) }

func (f *File) check(op string) error {
	if f == nil {
		return ErrInvalid
	}
	if f.isClosed {
		return &PathError{op, f.name, syscall.EBADF}
	}
	return nil
}

func (f *File) Name() string { return f.name }
func (f *File) Fd() uintptr  { return 0 }
func (f *File) Sync() error  { return nil }

func (f *File) Close() error {
	err := f.check("close")
	if err == nil {
		f.isClosed = true
	}
	return err
}

func (f *File) Read(b []byte) (int, error) {
	n, err := f.ReadAt(b, int64(f.place))
	f.place += n
	if n > 0 {
		err = nil
	}
	return n, err
}

func (f *File) ReadAt(b []byte, place int64) (int, error) {
	if err := f.check("read"); err != nil {
		return 0, err
	}
	n := 0
	if int(place) < len(f.of.bytes) {
		n = copy(b, f.of.bytes[place:])
	}
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}

func (f *File) Write(b []byte) (int, error) {
	if f != nil && f.flag&O_APPEND != 0 {
		f.place = len(f.of.bytes)
	}
	n, err := f.WriteAt(b, int64(f.place))
	f.place += n
	return n, err
}

func (f *File) WriteAt(b []byte, place int64) (int, error) {
	if err := f.check("write"); err != nil {
		return 0, err
	}
	if f == Stderr {
		for _, c := range b {
			put_error_byte(int(c))
		}
		return len(b), nil
	}
	if f == Stdout && !isArchive {
		writeAll(b)
		return len(b), nil
	}
	if f.flag&(O_WRONLY|O_RDWR) == 0 {
		return 0, &PathError{"write", f.name, syscall.EBADF}
	}
	e := f.of
	end := int(place) + len(b)
	if !e.isChange {
		e.bytes = append([]byte(nil), e.bytes...)
		e.isChange = true
	}
	if int(place) > len(e.bytes) {
		e.bytes = append(e.bytes, make([]byte, int(place)-len(e.bytes))...)
	}
	if end > len(e.bytes) {
		e.bytes = append(e.bytes[:place], b...)
	} else {
		copy(e.bytes[place:], b)
	}
	return len(b), nil
}

func (f *File) WriteString(s string) (int, error) { return f.Write([]byte(s)) }

func (f *File) Seek(offset int64, whence int) (int64, error) {
	if err := f.check("seek"); err != nil {
		return 0, err
	}
	n := int(offset)
	if whence == SEEK_CUR {
		n += f.place
	} else if whence == SEEK_END {
		n += len(f.of.bytes)
	}
	if n < 0 {
		return 0, &PathError{"seek", f.name, syscall.EINVAL}
	}
	f.place = n
	return int64(n), nil
}

func (f *File) Truncate(size int64) error {
	e := f.of
	for int(size) > len(e.bytes) {
		e.bytes = append(e.bytes, 0)
	}
	e.bytes = e.bytes[:size:size]
	e.isChange = true
	return nil
}

// ------ Folders and names

type FileMode uint32

const (
	ModeDir     FileMode = 1 << 31
	ModeSymlink FileMode = 1 << 27
	ModeType             = ModeDir | ModeSymlink
	ModePerm    FileMode = 0777
)

func (m FileMode) IsDir() bool     { return m&ModeDir != 0 }
func (m FileMode) IsRegular() bool { return m&ModeType == 0 }
func (m FileMode) Perm() FileMode  { return m & ModePerm }

func (m FileMode) String() string { // like drwxr-xr-x
	b := []byte("-rwxrwxrwx")
	if m.IsDir() {
		b[0] = 'd'
	}
	for i := range b[1:] {
		if m>>uint(8-i)&1 == 0 {
			b[i+1] = '-'
		}
	}
	return string(b)
}

type FileInfo interface {
	Name() string
	Size() int64
	Mode() FileMode
	ModTime() time.Time
	IsDir() bool
	Sys() interface{}
}

type fileInfo struct{ of *entry }

func (i fileInfo) Name() string {
	name := i.of.name
	for j := len(name) - 1; j >= 0; j-- {
		if name[j] == '/' && len(name) > 1 {
			return name[j+1:]
		}
	}
	return name
}
func (i fileInfo) Size() int64        { return int64(len(i.of.bytes)) }
func (i fileInfo) ModTime() time.Time { return time.Unix(0, 0) }
func (i fileInfo) IsDir() bool        { return i.of.isFolder }
func (i fileInfo) Sys() interface{}   { return nil }
func (i fileInfo) Mode() FileMode {
	if i.of.isFolder {
		return ModeDir | 0755
	}
	return 0644
}

func Stat(name string) (FileInfo, error) {
	f, err := Open(name)
	if err != nil {
		return nil, &PathError{"stat", name, syscall.ENOENT}
	}
	return fileInfo{f.of}, nil
}

func Lstat(name string) (FileInfo, error)    { return Stat(name) }
func (f *File) Stat() (FileInfo, error)      { return fileInfo{f.of}, f.check("stat") }
func (f *File) Chmod(mode FileMode) error    { return nil }
func Chmod(name string, mode FileMode) error { return nil }
func SameFile(a, b FileInfo) bool            { return a.(fileInfo).of.name == b.(fileInfo).of.name }
func Readlink(name string) (string, error)   { return "", &PathError{"readlink", name, syscall.EINVAL} }
func TempDir() string                        { return "tmp" }
func Getpid() int                            { return 1 }

func (f *File) names() []string {
	path := f.of.name
	if path != "" && path != "/" {
		path += "/"
	}
	var result []string
	known := map[string]bool{}
	for _, name := range names {
		if len(name) <= len(path) || name[:len(path)] != path || entries[name] == nil {
			continue
		}
		name = name[len(path):]
		for i := range name {
			if name[i] == '/' {
				name = name[:i]
				break
			}
		}
		if !known[name] {
			known[name] = true
			result = append(result, name)
		}
	}
	return result
}

func (f *File) Readdirnames(n int) ([]string, error) {
	if err := f.check("readdirent"); err != nil {
		return nil, err
	}
	all := f.names()
	if f.place > 0 && n > 0 {
		return nil, io.EOF
	}
	f.place = 1
	return all, nil
}

func (f *File) Readdir(n int) ([]FileInfo, error) {
	all, err := f.Readdirnames(n)
	var result []FileInfo
	for _, name := range all {
		if info, err := Stat(f.of.name + "/" + name); err == nil {
			result = append(result, info)
		}
	}
	return result, err
}

func Remove(name string) error {
	path := plain(name)
	if entries[path] == nil {
		return &PathError{"remove", name, syscall.ENOENT}
	}
	entries[path] = nil
	return nil
}

func RemoveAll(name string) error {
	path := plain(name)
	for _, other := range names {
		if other == path || len(other) > len(path) && other[:len(path)+1] == path+"/" {
			entries[other] = nil
		}
	}
	return nil
}

func Rename(from, to string) error {
	e := entries[plain(from)]
	if e == nil {
		return &PathError{"rename", from, syscall.ENOENT}
	}
	enter(plain(to), e.bytes).isChange = true
	return Remove(from)
}

func Mkdir(name string, mode FileMode) error {
	path := plain(name)
	if entries[path] != nil {
		return &PathError{"mkdir", name, syscall.EEXIST}
	}
	enter(path, nil).isFolder = true
	return nil
}

func MkdirAll(name string, mode FileMode) error {
	if entries[plain(name)] == nil {
		return Mkdir(name, mode)
	}
	return nil
}
