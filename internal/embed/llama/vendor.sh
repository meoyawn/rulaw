#!/bin/sh
# Copies the llama.cpp engine installed by Homebrew into this directory, so that
# a later `brew upgrade` cannot break the programs. Run it again to take a newer
# engine, then: go test ./internal/embed && go build -o bin/ ./cmd/...
set -eu
cd "$(dirname "$0")"
llama=$(brew --prefix llama.cpp) ggml=$(brew --prefix ggml) omp=$(brew --prefix libomp)

rm -rf include lib
mkdir include lib
cp "$llama/include/llama.h" "$ggml"/include/ggml*.h "$ggml/include/gguf.h" include/
cp "$llama/lib/libllama.1.dylib" "$ggml/lib/libggml.1.dylib" "$ggml/lib/libggml-base.1.dylib" \
	"$omp/lib/libomp.dylib" "$ggml"/libexec/*.so lib/
cp "$llama/LICENSE" lib/LICENSE.llama.cpp
cp "$omp/LICENSE.TXT" lib/LICENSE.libomp
chmod u+w lib/*

for file in lib/*.dylib lib/*.so; do
	otool -L "$file" | awk '/\/opt\/homebrew\/|\/usr\/local\// { print $1 }' | while read -r path; do
		install_name_tool -change "$path" "@rpath/$(basename "$path")" "$file" 2>/dev/null
	done
	install_name_tool -id "@rpath/$(basename "$file")" "$file" 2>/dev/null
	codesign --force --sign - "$file" 2>/dev/null
done
ln -s libllama.1.dylib lib/libllama.dylib
ln -s libggml.1.dylib lib/libggml.dylib
ln -s libggml-base.1.dylib lib/libggml-base.dylib
