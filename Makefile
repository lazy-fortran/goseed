# Fetches fortseed at a fixed commit and uses its rules. G2 is built from the seed. The Go compiler builds it for comparison only.
#   make -j4 test                 ARCH=riscv64 or ARCH=aarch64 for another processor, with qemu-user
MAKEFLAGS += --no-builtin-rules
FORTSEED_COMMIT := 87eb15e18eb1d1776961c16da395f44a25553b8d
# The archive of a release contains it already
FORTSEED ?= $(if $(wildcard fortseed/stage.mk),fortseed,build/fortseed-$(FORTSEED_COMMIT))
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

# One file with all sources of this repository and of fortseed, texts only
RELEASE := 1.0.2
.PHONY: archive
archive: $(FORTSEED)/stage.mk
	tar --format=ustar --mode='u=rwX,go=rX' --exclude=.git --exclude=.github --exclude=.gitignore --exclude=$(FORTSEED)/build --sort=name \
		--owner=0 --group=0 --numeric-owner --mtime='2026-12-28 00:00Z' --transform='s,^$(FORTSEED),fortseed,;s,^,goseed-$(RELEASE)/,' \
		-cf - $$(git ls-files) $(FORTSEED) | gzip -n9 > build/goseed-$(RELEASE).tar.gz
	cd build && sha256sum goseed-$(RELEASE).tar.gz | tee goseed-$(RELEASE).tar.gz.sha256
