# Fetches fortseed at a fixed commit and uses its rules. G2 is built from the seed. The Go compiler builds it for comparison only.
#   make -j4 test                 ARCH=riscv64 or ARCH=aarch64 for another processor, with qemu-user
MAKEFLAGS += --no-builtin-rules
FORTSEED_COMMIT := bda801289e04bc26ec42a81315dd6a8e7e0e1541
FORTSEED ?= build/fortseed-$(FORTSEED_COMMIT)
FIRST := g1
STAGE := g2
SOURCES := g2.go
SUFFIX := go
include $(FORTSEED)/stage.mk

build/fortseed-$(FORTSEED_COMMIT)/stage.mk:
	@mkdir -p $(@D)
	git -C $(@D) init -q
	git -C $(@D) fetch -q --depth 1 https://github.com/lazy-fortran/fortseed $(FORTSEED_COMMIT)
	git -C $(@D) -c advice.detachedHead=false checkout -q FETCH_HEAD

build/host: g2.go host.go
	go build -o $@ $^
include g3.mk
