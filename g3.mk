# G3 is built by G2 and translates itself. With the sources of Go 1.5.4 and the few packages of library/ it translates programs
# that use the library of Go, such as the compiler, assembler and linker of Go 1.5.4
G3 := $(patsubst %,g3/%.go,text constants types output operands operators expressions calls statements declarations main)
T3 := $(B)/tests/g3
GO_SHA256 := 002acabce7ddc140d0d55891f9d4fcfbdd806b9332fb8b110c91bc91afb0bc93
GO := $(B)/go
P := $(B)/programs

$(B)/g3-by-g2: $(G3) $(B)/g2
	cat $(G3) | $(RUN) $(B)/g2 > $@.a2
	cat $@.a2 $(FORTSEED)/runtime.a2 | $(RUN) $(S)/a2 > $@.new && mv $@.new $@
$(B)/g3: $(B)/g3-by-g2 g3/runtime.a2
	cat $(G3) | $(RUN) $< > $@.a2
	cat $@.a2 g3/runtime.a2 | $(RUN) $(S)/a2 > $@.new && mv $@.new $@
build/host-g3: $(G3) host.go
	@mkdir -p $@.folder && ln -sf $(abspath $^) $@.folder
	cd $@.folder && go build -o ../$(@F) $(notdir $^)
$(B)/same-g3: $(B)/g3 build/host-g3
	cat $(G3) | $(RUN) $< | cmp - $<.a2
	cat $(G3) | build/host-g3 | cmp - $<.a2
	@touch $@

# The library: the sources of Go, except for the packages near the system and the processor
build/go1.5.4.tar.gz:
	@mkdir -p $(@D)
	curl -fsSL -o $@.new https://dl.google.com/go/go1.5.4.src.tar.gz
	echo "$(GO_SHA256)  $@.new" | sha256sum -c -
	mv $@.new $@
$(GO)/VERSION: build/go1.5.4.tar.gz
	@mkdir -p $(@D)
	tar -xzf $< -C $(@D) --strip-components=1
	touch $@
$P/library: $(GO)/VERSION $(shell find library -name '*.go')
	rm -rf $@ && mkdir -p $@
	cd $(GO)/src && find . -name '*.go' ! -name '*_test.go' ! -path '*/testdata/*' | tar -cf $(abspath $@).tar -T -
	tar -xf $@.tar -C $@ && rm $@.tar
	cd $@ && rm -r runtime reflect os syscall sync go/doc time/sleep.go time/tick.go time/sys_* time/zoneinfo_*
	cp -r library/. $@

# GNU tar has to be told the usual format. BusyBox knows no other one, and only one folder with -C
export TAR := tar $(if $(findstring GNU,$(shell tar --version 2> /dev/null)),--format=ustar)

# $(1) = folder of the program $@, $(2) = where it stands beside $@, empty for a part of the library. The library is there too
define program =
@printf '%s' '-I library -D linux -D math_big_pure_go $(1)' > $@.commands
$(TAR) -chf $@.tar -C $(@D) $(@F).commands library $(2)
$(RUN) $(B)/g3 < $@.tar > $@.a2
cat $@.a2 g3/runtime.a2 | $(RUN) $(S)/a2 > $@.new && mv $@.new $@
@rm $@.tar
endef

$(T3)/library: $P/library
	@mkdir -p $(@D)
	ln -sfn $(abspath $<) $@
$(T3)/%.program: tests/g3/%.go $(B)/g3 g3/runtime.a2 $(T3)/library
	@mkdir -p $@.folder && ln -sf $(abspath $<) $@.folder
	$(call program,$(@F).folder,$(@F).folder)
$(T3)/%.passed: $(T3)/%.program tests/g3/%.expected
	timeout 60 $(RUN) $< < /dev/null > $@.output
	cmp $@.output tests/g3/$*.expected
	@touch $@
$(T3)/stopped_%.passed: $(T3)/stopped_%.program tests/g3/stopped_%.expected
	timeout 60 $(RUN) $< < /dev/null 2> $@.output > /dev/null; test $$? = 2
	cmp $@.output tests/g3/stopped_$*.expected
	@touch $@
$(T3)/rejected_%.passed: tests/g3/rejected_%.go $(B)/g3
	@mkdir -p $(@D)
	$(RUN) $(B)/g3 < $< > /dev/null 2> $@.error; test $$? = 1
	@test -s $@.error
	@touch $@

G3_TESTS := $(wildcard tests/g3/*.go)
.PHONY: test-g3 go
test: test-g3
test-g3: $(G3_TESTS:tests/%.go=$(B)/tests/%.passed) $(B)/same-g3
	@echo "g3 translates itself to the same bytes and $(words $(G3_TESTS)) test programs correctly on $(ARCH)"

# ------ Go 1.5.4: its compiler, assembler and linker, translated by G3, build themselves and the go command as programs for Linux.
# tools/plan.go writes the rules
$P/plan: tools/plan.go $(B)/g3 g3/runtime.a2 $P/library
	@mkdir -p $@.folder && ln -sf $(abspath $<) $@.folder
	$(call program,plan.folder,plan.folder)
$(GO)/rules.mk: $P/plan
	printf '%s' 'VERSION=go1.5.4 plan compile asm link pack go' > $(GO)/plan.arguments
	cd $(GO) && { echo plan.arguments; find src -name '*.go' ! -path '*/testdata/*' -o -name '*.[hs]'; } > $(abspath $P)/plan.files
	$(TAR) -cf $P/plan.input -C $(GO) -T $(abspath $P)/plan.files
	$(RUN) $< < $P/plan.input > $P/plan.output
	tar -xf $P/plan.output -C $(GO)
	cp $(GO)/src/cmd/internal/obj/zbootstrap.go $P/library/cmd/internal/obj/
	cp $(GO)/src/cmd/go/zdefaultcc.go $P/library/cmd/go/
	mv $(GO)/- $@
$(patsubst %,$P/%,compile asm link pack): $P/%: $(GO)/rules.mk $(B)/g3 g3/runtime.a2
	$(call program,library/cmd/$*)

go: $(GO)/rules.mk $(patsubst %,$P/%,compile asm link pack)
	+$(MAKE) --no-builtin-rules -f go.mk GO=$(GO) P=$P

# ------ The present Go
.PHONY: present
present: go
	+$(MAKE) --no-builtin-rules -f later.mk GO=$(GO)
