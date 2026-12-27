# Builds the programs of Go 1.5.4 below $(GO) with its translated tools in $P. Called by g3.mk, which sets RUN
.PHONY: all
.DELETE_ON_ERROR:
all: $(patsubst %,$(GO)/bin/%,compile asm link pack go)
	cd $(GO)/bin && sha256sum -c $(abspath go1.5.4.sha256)
	@echo "the tools of Go 1.5.4, grown from the seed, are the same as in its official distribution"

# $(1) = tool, $(2) = arguments, $(3) = files that it needs, $(4) = files that it writes. The names begin in the tree of Go
define use =
@mkdir -p $(@D)
@printf '%s' 'PWD=$(if $(filter link,$(1)),/tmp/workdir/go/src,/usr/local/go) $(1) $(2)' > $@.arguments
@tar --format=ustar -cf $@.input -C $(@D) $(@F).arguments -C $(abspath $(GO)) $(3)
$(RUN) $P/$(1) < $@.input > $@.output
@tar -xf $@.output -C $(GO) $(4)
@rm $@.input $@.output $@.arguments
endef

include $(GO)/rules.mk
