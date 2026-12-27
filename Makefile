# Fetches fortseed at a fixed commit and uses its rules. Until G1 exists, the Go compiler builds G2 first.
#   make -j4 test                 ARCH=riscv64 or ARCH=aarch64 for another processor, with qemu-user
FORTSEED_COMMIT := 26e8f61a768097996fe94612adc010698dc2f32d
FORTSEED ?= build/fortseed-$(FORTSEED_COMMIT)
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
