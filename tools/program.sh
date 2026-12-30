# sh tools/program.sh ARCH RESULT PACKAGE [FOLDER]
# Translates a program with G3. PACKAGE is its folder, in the library or below FOLDER. bootstrap.sh ARCH library comes first
set -eu
b=build/$1 result=$2 package=$3 folder=${4:-}
run=$(cat $b/run)
# GNU tar has to be told the usual format. BusyBox knows no other one
format=
case $(tar --version 2> /dev/null) in *GNU*) format=--format=ustar ;; esac
rm -rf "$result.files"
mkdir -p "$result.files"
printf '%s' "-I library -D linux -D math_big_pure_go $package" > "$result.files/commands"
ln -s "$(realpath $b/programs/library)" "$result.files/library"
[ -z "$folder" ] || ln -s "$(realpath "$folder")/$package" "$result.files/$package"
(cd "$result.files" && tar $format -chf ../files.$$ commands library $([ -z "$folder" ] || echo "$package"))
mv "$(dirname "$result")/files.$$" "$result.tar"
$run $b/g3 < "$result.tar" > "$result.a2"
cat "$result.a2" g3/runtime.a2 | $run $b/a2 > "$result.new"
mv "$result.new" "$result"
rm -r "$result.tar" "$result.files"
