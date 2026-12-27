# goseed

A Go compiler that builds itself from a few bytes, on the way to the present Go, without C.

| Step | Written in | Translates | State |
|---|---|---|---|
| [fortseed](https://github.com/lazy-fortran/fortseed): seed, A1, A2, F0 | bytes, assembly | the Fortran of F0 | runs on three processors |
| G1, [g1.f90](g1.f90) | Fortran of F0, 2,600 tokens and the common 5,200 | the Go of `g2.go` | runs, builds G2 |
| G2, [g2.go](g2.go) | Go, 10,200 tokens | a subset of Go, itself | runs, translates itself |
| G3 … | Go | what the compiler of Go 1.5 needs | open |
| Go 1.5, downloaded | Go | Go | |
| Go 1.17, 1.20, 1.22, 1.24, present | Go | Go | |

The usual path starts with Go 1.4, which is written in C. The [conditions of the Go project](https://go.dev/doc/install/source): 1.5 to 1.19 need Go 1.4 or newer, 1.20 needs 1.17, 1.22 needs 1.20, later versions need the even one two before.

## G1

It knows only what `g2.go` uses: `int`, `bool` and `string`, constants, arrays of `int` outside of functions, functions with at most one result, `if`, `for`, `return` and the short assignments. A string is an argument or a
constant, and its bytes are read as `int(s[i])`. Types are compared everywhere. Every index and every division is checked while the program runs, and a shift by less than 0 or more than 63 bits stops it, although Go
defines the latter.

## G2

It knows `int`, `bool`, `string`, `byte` and `int32` as elements, arrays, slices as arguments, `struct`, functions with one result, constants, `if`, `for` and `switch`. Every index and division is checked, as Go demands. It
has no memory at run time, no pointers, maps, interfaces, closures, goroutines or packages.

## What Go 1.5 needs in addition

| Part of Go 1.5 | Tokens |
|---|---:|
| compiler | 405,700 |
| assembler, linker and what they share | 286,800 |
| runtime | 217,600 |

The compiler uses pointers, slices everywhere, maps (about 105 places), closures, interfaces, `defer` (14), `go` (2), channels (47 lines), `float64`, `complex128` and about 40 packages of the standard library.
It uses no generics and no C. Memory is never freed in the first stages, so they need no garbage collector.

## Run it

```sh
make -j4 test                 # for this computer: x86-64, ARM64 (aarch64) or RISC-V (riscv64)
make -j4 test ARCH=riscv64    # for another processor, with qemu-user
```

The Makefile downloads [fortseed](https://github.com/lazy-fortran/fortseed) at a fixed commit. It builds G1, G2 and G2 with itself. The test also builds G2 with the usual Go compiler. That one has to write the same
bytes, so a hidden error in one of the two ways would show. `tests/` holds programs, in `tests/g1/` those for G1, whose output comes from the usual compiler (`NAME.expected`), and programs that must be rejected or stopped.

## Plan

1. The next files in this order: packages, pointers and memory, slices, methods, interfaces, maps, closures, `defer`, real numbers.
2. A small runtime of our own on the operations of the starter, with goroutines that run one after the other.
3. Go 1.5 translates itself, and the result is compared with a build through Go 1.4.

Open: which parts of the standard library of Go 1.5 are used unchanged, and which operating system the first Go programs expect.

Rules that all languages share: [fortseed](https://github.com/lazy-fortran/fortseed#rules-for-all-of-them). MIT licence.

Go is a trademark of Google. This project is independent of the owner and not endorsed by it.
