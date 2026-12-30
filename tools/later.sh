# From Go 1.5.4 to the present version, each one built by the one before with its own make.bash. The last one builds itself again. Its build leaves
# CGO_ENABLED open like the official one, since the build writes this setting into the program go. Read by bootstrap.sh after go.sh
last=1.27.5
l=build/later

first_go() {
  rm -rf $l/1.5.4
  mkdir -p $l/1.5.4/go/pkg/tool/linux_amd64 $l/1.5.4/go/pkg/include $l/1.5.4/go/bin
  cp -r $go/src $go/VERSION $l/1.5.4/go
  cp $go/src/runtime/textflag.h $go/src/runtime/funcdata.h $l/1.5.4/go/pkg/include
  for one in compile asm link pack; do cp $go/bin/$one $l/1.5.4/go/pkg/tool/linux_amd64; done
  cp $go/bin/go $l/1.5.4/go/bin
  chmod +x $l/1.5.4/go/bin/go $l/1.5.4/go/pkg/tool/linux_amd64/*
  touch "$1"
}
next_go() {                                          # RESULT ARCHIVE STATE OF THE ONE THAT BUILDS IT
  folder=$(realpath "${1%/*}") source=$(realpath "${3%/*}")
  rm -rf "$folder"
  mkdir -p "$folder/home"
  tar -xzf "$2" -C "$folder"
  (cd "$folder/go/src" && env -i PATH="$PATH" HOME="$folder/home" TMPDIR="$folder/home" $setting GOMAXPROCS="$jobs_limit" \
    GOTOOLCHAIN=local GOPROXY=off GOTELEMETRY=off GOROOT_BOOTSTRAP="$source/go" bash ./make.bash > ../../log 2>&1) ||
    { tail "$folder/log"; exit 1; }
  touch "$1"
}

build ../later/1.5.4/built first_go $go/made.state
before=1.5.4
setting=CGO_ENABLED=0
for version in 1.17.13 1.20.14 1.22.12 1.24.13 1.26.12 $last again; do
  number=$version
  if [ $version = again ]; then number=$last setting=; fi
  archive=go$number.src.tar.gz
  download build/$archive https://dl.google.com/go/$archive "$(sed -n "s/  *$archive\$//p" later.sha256)"
  build ../later/$version/built next_go build/$archive $b/../later/$before/built.state
  before=$version
done
(cd $l/again/go && sha256sum -c "$here/go$last.sha256")
echo "Go $last, grown from the seed, is the same as in its official distribution"
