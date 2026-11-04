#!/usr/bin/env sh
set -eu

binary_path="${XDG_BIN_HOME:-${HOME}/.local/bin}/crack"
if [ -e "$binary_path" ]; then
  rm -f "$binary_path"
  echo "removed crack from $binary_path"
else
  echo "crack was not found at $binary_path"
fi
