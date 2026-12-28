#!/bin/sh
# Takes vec1.c from a release of SQLite: vendor.sh 3.55.0
set -eu
cd "$(dirname "$0")"
curl -fsSL -o vec1.c "https://raw.githubusercontent.com/sqlite/sqlite/version-$1/ext/vec1/vec1.c"
grep -m1 'define VEC1_VERSION' vec1.c
