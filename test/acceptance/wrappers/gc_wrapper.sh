#!/bin/bash
# Wrapper to run gc with deb_sysroot's dynamic linker and library path

DEB_SYSROOT="/home/marlonsc/.cache/bazel/_bazel_marlonsc/72634db266b4c559a358d3fe4f6172be/external/+deb_sysroot+cc_sysroot_noble_amd64"
DYNAMIC_LINKER="$DEB_SYSROOT/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2"
LIB_PATH="$DEB_SYSROOT/usr/lib/x86_64-linux-gnu"

# The real gc binary is passed via GC_REAL_BIN environment variable
REAL_GC="${GC_REAL_BIN:-gc}"

# Execute with deb_sysroot's dynamic linker
exec "$DYNAMIC_LINKER" --library-path "$LIB_PATH" "$REAL_GC" "$@"
