# goseed

A Go compiler that builds itself from a few bytes and then the official Go 1.27.5, byte for byte. No C is needed.

| Step | Written in | Translates | State |
|---|---|---|---|
| [fortseed](https://github.com/lazy-fortran/fortseed): seed, A1, A2, F0 | bytes, assembly | the Fortran of F0 | runs on three processors |
| G1, [g1.f90](g1.f90) | Fortran of F0, 2,600 tokens and the common 5,200 | the Go of `g2.go` | runs, builds G2 |
| G2, [g2.go](g2.go) | Go, 10,200 tokens | a subset of Go, itself | runs, translates itself |
| G3, [g3/](g3) | the Go of G2, 8,500 lines | Go 1.5 without goroutines, itself | runs, translates itself and Go 1.5.4 |
| Go 1.5.4, downloaded | Go | Go | its compiler, assembler, linker and `pack` are the same bytes as in the official distribution |
| Go 1.17, 1.20, 1.22, 1.24, 1.26, 1.27.5 | Go | Go | all ten programs of 1.27.5 are the same bytes as in the official distribution |

The usual path starts with Go 1.4, which is written in C. The [conditions of the Go project](https://go.dev/doc/install/source): 1.5 to 1.19 need Go 1.4 or newer, 1.20 needs 1.17, 1.22 needs 1.20, later versions need the even one two before.

The archives of Go also hold translated C and C++, files `.syso` for the race detector and for BoringCrypto. The build does not use them, and neither do programs, unless you ask for them with `-race` or `GOEXPERIMENT=boringcrypto`.

## G1

It knows only what `g2.go` uses: `int`, `bool` and `string`, constants, arrays of `int` outside of functions, functions with at most one result, `if`, `for`, `return` and the short assignments. A string is an argument or a
constant, and its bytes are read as `int(s[i])`. Types are compared everywhere. Every index and every division is checked while the program runs, and a shift by less than 0 or more than 63 bits stops it, although Go
defines the latter.

## G2

It knows `int`, `bool`, `string`, `byte` and `int32` as elements, arrays, slices as arguments, `struct`, functions with one result, constants, `if`, `for` and `switch`. Every index and division is checked, as Go demands. It
has no memory at run time, no pointers, maps, interfaces, closures, goroutines or packages.

## G3

It translates packages with everything that the compiler of Go 1.5.4 uses: pointers, slices, maps, methods, interfaces, closures, `defer` and `recover`, real numbers, exact constants. Goroutines, channels and calculations with complex numbers are
rejected with a message. Memory is never given back. Only functions and types that a program uses are translated.

Its input is one file or a tar archive. The first file of an archive holds the folders of packages, the build tags and the folder of the program:

```
-I library -D linux -D math_big_pure_go library/cmd/compile
```

The output is [assembly for every processor](https://github.com/lazy-fortran/fortseed/blob/main/docs/assembly.md). A translated program reads its arguments and files from an archive too and writes one.

[library/](library) holds the packages near the system: `runtime`, `memory`, `reflect`, `os`, `syscall`, `sync` and small parts of others, 2,400 lines. All other packages, such as `fmt`, `strconv` and `math/big`, are the unchanged ones of Go 1.5.4.

## Go 1.5.4

`sh bootstrap.sh go` translates the compiler, assembler, linker and `pack` of Go 1.5.4 with G3. These four tools, still running on the operations of the seed, build themselves and the `go` command as programs for Linux on x86-64.
[tools/plan.go](tools/plan.go) finds the files and options of every package with `go/build`, as the `go` command does.
At the end the SHA-256 values are compared with those of the [official distribution](https://go.dev/dl/#go1.5.4).

## Go 1.27.5

`sh bootstrap.sh present` goes on from Go 1.5.4. Each version is built by the one before with its own `make.bash`, and the last one builds itself once more. Then `go`, `gofmt` and the eight tools, among them
the compiler and the linker, are compared with the [official distribution](https://go.dev/dl/#go1.27.5) for Linux on x86-64.

## Run it

```sh
sh bootstrap.sh            # G1, G2 and G3 for this computer: x86-64, ARM64 (aarch64) or RISC-V (riscv64), into build/x86_64
sh bootstrap.sh riscv64    # for another processor, with qemu-user
fo test                    # tests this processor and all others that qemu-user runs here
sh bootstrap.sh go         # the tools of Go 1.5.4 for Linux on x86-64, below build/ARCH/go/bin
sh bootstrap.sh present    # Go 1.27.5, below build/later/again/go. JOBS=4 limits the programs at the same time
```

`bootstrap.sh` downloads [fortseed](https://github.com/lazy-fortran/fortseed) at the commit in `fpm.toml` and the sources of Go 1.5.4 with a fixed SHA-256 value. It builds G1, G2, G2 with itself, G3 and G3 with itself. The test also builds G2 and G3 with the usual
Go compiler. That one has to write the same bytes, so a hidden error in one of the two ways would show. `tests/` holds programs, in `tests/g1/` and `tests/g3/` those for G1 and G3, whose output comes from the usual compiler
(`NAME.expected`), and programs that must be rejected or stopped. The tests are written in Fortran and run with [fo](https://github.com/lazy-fortran/fo) or fpm.

Rules that all languages share: [fortseed](https://github.com/lazy-fortran/fortseed#rules-for-all-of-them).

Licensed under [MIT](LICENSE-MIT) or [BSD with 3 clauses](LICENSE-BSD), the licence of Go, as you like (`MIT OR BSD-3-Clause`). MIT applies unless you choose the other one.

Go is a trademark of Google. This project is independent of the owner and not endorsed by it.

## Origin

Everything here was written for this project, by Christopher Albert with the help of AI programs. No code was copied or translated from another compiler. [Origin, prior art and licences](https://github.com/lazy-fortran/fortseed/blob/main/docs/origin.md) names the projects that built compilers from a few bytes before, above all [stage0](https://github.com/oriansj/stage0-posix), [GNU Mes](https://www.gnu.org/software/mes/) and [live-bootstrap](https://github.com/fosslinux/live-bootstrap), and the ideas that come from them. The Go distribution is downloaded and keeps its licence (BSD-3-Clause), also in the programs built from it. The declarations in [library/](library) that programs rely on, for example in `os` and `reflect`, are those of Go, © The Go Authors. The code behind them is our own.

## No warranty, no liability

This applies whichever licence you choose, and in addition to its own terms:

- Everything here is provided free of charge and as it is, without warranty of any kind, whether express or implied. That includes fitness for a purpose, freedom from errors, security and the rights of others.
- As far as the law permits, the authors and contributors are not liable for any damage, direct or indirect, that arises from this software, from its use, from programs made with it, or from the fact that it
  cannot be used. That includes lost data, lost profit, interrupted work, damaged devices and gaps in security.
- Nobody is obliged to give support, corrections or updates.
- You use it at your own risk and check yourself whether it suits your purpose. It is not made for uses where an error could endanger people, property or the environment.
