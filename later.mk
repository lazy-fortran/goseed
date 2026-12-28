# From Go 1.5.4 to the present version, each one built by the one before with its own make.bash. The last one builds itself again.
# Called by g3.mk after the target go. GO is the tree of Go 1.5.4. The last build leaves CGO_ENABLED open like the official one,
# since the build writes this setting into the program go
LAST := 1.27.5
VERSIONS := 1.17.13 1.20.14 1.22.12 1.24.13 1.26.12 $(LAST)
L := build/later
.PHONY: all
.DELETE_ON_ERROR:
all: $L/again/built
	cd $L/again/go && sha256sum -c $(abspath go$(LAST).sha256)
	@echo "Go $(LAST), grown from the seed, is the same as in its official distribution"

$L/1.5.4/built: $(GO)/bin/go
	mkdir -p $(@D)/go/pkg/tool/linux_amd64 $(@D)/go/pkg/include $(@D)/go/bin
	cp -r $(GO)/src $(GO)/VERSION $(@D)/go
	cp $(GO)/src/runtime/textflag.h $(GO)/src/runtime/funcdata.h $(@D)/go/pkg/include
	cp $(patsubst %,$(GO)/bin/%,compile asm link pack) $(@D)/go/pkg/tool/linux_amd64
	cp $< $(@D)/go/bin
	chmod +x $(@D)/go/bin/go $(@D)/go/pkg/tool/linux_amd64/*
	touch $@

# $(1) = name, $(2) = version, $(3) = the one that builds it, $(4) = settings
define version =
build/go$(2).src.tar.gz:
	curl -fsSL -o $$@.new https://dl.google.com/go/$$(@F)
	grep ' $$(@F)$$$$' later.sha256 | sed 's|  .*|  $$@.new|' | sha256sum -c -
	mv $$@.new $$@
endef
define build =
$L/$(1)/built: build/go$(2).src.tar.gz $L/$(3)/built
	mkdir -p $$(@D)/home
	tar -xzf $$< -C $$(@D)
	cd $$(@D)/go/src && env -i PATH="$$$$PATH" HOME=$(abspath $L)/$(1)/home TMPDIR=$(abspath $L)/$(1)/home $(4) \
		GOTOOLCHAIN=local GOPROXY=off GOTELEMETRY=off GOROOT_BOOTSTRAP=$(abspath $L)/$(3)/go bash ./make.bash > ../../log 2>&1 \
		|| { tail ../../log; exit 1; }
	touch $$@
endef
BEFORE := 1.5.4
$(foreach v,$(VERSIONS),$(eval $(call version,$v,$v))$(eval $(call build,$v,$v,$(BEFORE),CGO_ENABLED=0))$(eval BEFORE := $v))
$(eval $(call build,again,$(LAST),$(LAST)))
