#!/bin/sh
# G1, G2 and G3 from the seed, into build/ARCH, without another compiler. It needs a shell with the usual tools, and git unless fortseed is here.
#   sh bootstrap.sh            for this processor
#   sh bootstrap.sh riscv64    or aarch64, x86_64: for another one, with qemu-user
#   sh bootstrap.sh go         the tools of Go 1.5.4 for Linux on x86-64, build/ARCH/go/bin
#   sh bootstrap.sh present    Go 1.27.5, build/later/again/go. JOBS=8 limits the number of programs at the same time
#   sh bootstrap.sh g2         only G1 and G2
#   sh bootstrap.sh library    G3 and the packages with which it translates programs
#   sh bootstrap.sh archive    the archive of a release, build/goseed-VERSION.tar.gz
set -eu
cd "$(dirname "$0")"
# fortseed stands in a folder here, as in the archive of a release, where FORTSEED says, or is fetched at the commit in fpm.toml
fortseed=${FORTSEED:-fortseed}
if [ ! -d "$fortseed" ]; then
  fortseed=build/dependencies/fortseed
  revision=$(sed -n 's/^fortseed = .*rev = "\([0-9a-f]*\)".*/\1/p' fpm.toml)
  if [ "$(git -C $fortseed rev-parse HEAD 2> /dev/null)" != "$revision" ]; then
    git init -q $fortseed
    git -C $fortseed fetch -q --depth 1 https://github.com/lazy-fortran/fortseed "$revision"
    git -C $fortseed -c advice.detachedHead=false checkout -qf FETCH_HEAD
  fi
fi
. "$fortseed/language.sh"
scripts="bootstrap.sh tools/go.sh tools/later.sh"
[ $# -gt 0 ] || set -- g3
here=$PWD

# G3 has a runtime of its own
g3_program() {                                       # RESULT COMPILER SOURCES
  result=$1 compiler=$2
  shift 2
  cat "$@" | $run "$compiler" > "${result%.new}.a2"
  assemble "$result" "${result%.new}.a2" g3/runtime.a2
}
g3() {
  sources=$(for one in text constants types output operands operators expressions calls statements declarations main; do echo g3/$one.go; done)
  build g3-by-g2 by $b/g2 $sources
  behind=g3/runtime.a2
  build g3 g3_program $b/g3-by-g2 $sources
  behind=
}

# The library: the sources of Go 1.5.4, except for the packages near the system and the processor
library() {
  g3
  download build/go1.5.4.tar.gz https://dl.google.com/go/go1.5.4.src.tar.gz 002acabce7ddc140d0d55891f9d4fcfbdd806b9332fb8b110c91bc91afb0bc93
  build go/source unpacked build/go1.5.4.tar.gz
  behind=$(find library -name '*.go' | LC_ALL=C sort)
  build programs/library packages build/go1.5.4.tar.gz
  behind=
}
unpacked() { rm -rf $b/go; mkdir -p $b/go; tar -xzf "$2" -C $b/go --strip-components=1; touch "$1"; }
packages() {
  mkdir -p "$1"
  (cd $b/go/src && find . -name '*.go' ! -name '*_test.go' ! -path '*/testdata/*' | tar -cf "$here/$1.tar" -T -)
  tar -xf "$1.tar" -C "$1"
  rm "$1.tar"
  (cd "$1" && rm -r runtime reflect os syscall sync go/doc time/sleep.go time/tick.go time/sys_* time/zoneinfo_*)
  cp -r library/. "$1"
}

# One file with all sources of this repository and of fortseed, texts only
archive() {
  version=$(sed -n 's/^version = "\(.*\)"/\1/p' fpm.toml)
  tar --format=ustar --mode='u=rwX,go=rX' --exclude=.git --exclude=.github --exclude=.gitignore --exclude="$fortseed/build" --sort=name \
    --owner=0 --group=0 --numeric-owner --mtime='2026-12-28 00:00Z' --transform="s,^$fortseed,fortseed,;s,^,goseed-$version/," \
    -cf - $(git ls-files) "$fortseed" | gzip -n9 > "build/goseed-$version.tar.gz"
  (cd build && sha256sum "goseed-$version.tar.gz" | tee "goseed-$version.tar.gz.sha256")
}

build_stage g1 g2 g2.go
for target in "$@"; do
  case $target in
    g2) ;;
    g3 | library | archive) $target ;;
    go) library; . tools/go.sh ;;
    present) library; . tools/go.sh; . tools/later.sh ;;
    *) echo "unknown: $target, see the first lines of bootstrap.sh" >&2; exit 1 ;;
  esac
done
