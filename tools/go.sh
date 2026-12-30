# Go 1.5.4: its compiler, assembler and linker, translated by G3, build themselves and the go command as programs for Linux. Read by bootstrap.sh
go=$b/go
p=$b/programs
format=
case $(tar --version 2> /dev/null) in *GNU*) format=--format=ustar ;; esac

# tools/plan.go writes the steps
plan_of_steps() {
  mkdir -p $p/source/plan
  cp tools/plan.go $p/source/plan
  sh tools/program.sh "$arch" $p/plan plan $p/source
  printf '%s' 'VERSION=go1.5.4 plan compile asm link pack go' > $go/plan.arguments
  (cd $go && { echo plan.arguments; find src -name '*.go' ! -path '*/testdata/*' -o -name '*.[hs]'; }) > $p/plan.files
  tar $format -cf $p/plan.input -C $go -T $p/plan.files
  $run $p/plan < $p/plan.input > $p/plan.output
  tar -xf $p/plan.output -C $go
  cp $go/src/cmd/internal/obj/zbootstrap.go $p/library/cmd/internal/obj/
  cp $go/src/cmd/go/zdefaultcc.go $p/library/cmd/go/
  mv $go/- "$1"
}
tool() { sh tools/program.sh "$arch" "$1" "library/cmd/$(basename "$1" .new)"; }

next() { all_done; }
use() { start use_now "$@"; }                        # TOOL FILES RESULTS ARGUMENTS, all files are named relative to the tree
use_now() {
  target=${3%% *}
  mkdir -p "$go/$(dirname "$target")"
  place=/usr/local/go
  [ "$1" != link ] || place=/tmp/workdir/go/src
  printf '%s' "PWD=$place $1 $4" > "$go/$target.arguments"
  tar $format -cf "$go/$target.input" -C $go "$target.arguments" $2
  $run $p/$1 < "$go/$target.input" > "$go/$target.output"
  tar -xf "$go/$target.output" -C $go $3
  rm "$go/$target.input" "$go/$target.output" "$go/$target.arguments"
}
copy() { mkdir -p "$go/$(dirname "$2")"; cp "$go/$1" "$go/$2"; }
tools_of_go() {
  . "$2"
  next
  touch "$1"
}

behind=g3/runtime.a2
build go/steps plan_of_steps tools/plan.go tools/program.sh $b/g3 $p/library.state
for one in compile asm link pack; do start build programs/$one tool $b/g3 tools/program.sh $go/steps; done
next
behind=
build go/made tools_of_go $go/steps $p/compile $p/asm $p/link $p/pack
(cd $go/bin && sha256sum -c "$here/go1.5.4.sha256")
echo "the tools of Go 1.5.4, grown from the seed, are the same as in its official distribution"
