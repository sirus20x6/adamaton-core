# cppexample — canonical cgo + C++23 scaffolding

This package is the reference pattern for every p2p hot path written in C++.
Part 3 (audit similarity) follows this exact layout. If you change anything
that affects the build pipeline here, update Part 3 too.

## What it does

A trivial `Version()` function. The C++ side (`cppexample.cpp`) exposes
`extern "C" const char* p2p_cppexample_version()` returning a static-storage
semver string. The Go side (`../cppexample_cgo.go`) calls it via cgo and
wraps the result in a Go string with `C.GoString`.

The library is intentionally tiny — its job is to validate the build
pipeline (cgo + `-std=c++23 -fno-exceptions -fno-rtti` + ARM64 cross),
not to do real work.

## Layout (Layout A)

```
core/p2p/cppexample/
  cppexample.go              Go shell (exported API)
  cppexample_cgo.go          cgo wrapper (#cgo flags + C.GoString call)
  cppexample_cgo.cpp         one-line shim: #include "cxx/cppexample.cpp"
  cppexample_test.go         Go test
  cxx/
    include/p2p_cppexample_capi.h   C ABI header (used by cgo + standalone)
    cppexample.cpp                  real C++ implementation
    third_party/doctest.h           single-header test framework
    tests/cppexample_test.cpp       standalone C++ tests
    README.md                       this file
```

### Why the `cppexample_cgo.cpp` shim?

cgo only auto-discovers `.cpp` files **in the package directory**, not in
subdirectories. To keep the real source in `cxx/cppexample.cpp` (matching
the documented FFI layout in `docs/p2p-plan/01-contracts.md`), the shim in
the package directory just `#include`s the real translation unit. No code
lives in the shim. This is Layout A from the part-1 spec.

If you need the simpler Layout B (a single `.cpp` directly alongside the
`.go` files), delete the shim, move `cxx/cppexample.cpp` up to the package
dir, and update the standalone build command below.

## Build & test

### Standalone C++ (fast iteration, no Go toolchain)

```bash
cd core/p2p/cppexample/cxx
g++ -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic \
    -I include -I third_party \
    cppexample.cpp tests/cppexample_test.cpp \
    -o /tmp/p2p_cppexample_test && /tmp/p2p_cppexample_test
```

Expected output:

```
[doctest] doctest version is "2.5.0"
[doctest] test cases: 2 | 2 passed | 0 failed | 0 skipped
[doctest] assertions: 7 | 7 passed | 0 failed |
[doctest] Status: SUCCESS!
```

### Go test (exercises cgo + C++)

From the `core/` repo root:

```bash
GOWORK=off go test ./p2p/cppexample/...
```

`GOWORK=off` is needed when running inside an Adamaton worktree of the
`core` sub-repo, because the umbrella's `go.work` only references the
canonical `./core` path, not worktrees. From a canonical checkout the flag
is unnecessary.

## ARM64 cross-compile (pi5 target)

From the `core/` repo root with `g++-aarch64-linux-gnu` installed:

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=1 \
    CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ \
    go build ./p2p/cppexample/...
```

To verify a working binary is actually aarch64 (compiles a test binary
under `/tmp` and inspects the ELF header):

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=1 \
    CC=aarch64-linux-gnu-gcc CXX=aarch64-linux-gnu-g++ \
    go test -c -o /tmp/p2p_cppexample_arm64.test ./p2p/cppexample/
file /tmp/p2p_cppexample_arm64.test
# Expected: ELF 64-bit LSB executable, ARM aarch64, ...
```

If the cross-toolchain is missing, install it:

```bash
sudo apt install g++-aarch64-linux-gnu       # Debian/Ubuntu
sudo pacman -S aarch64-linux-gnu-gcc          # Arch
```

This pattern was verified locally during Part 1 — produces a working
aarch64 ELF binary.

## FFI discipline (carry these forward to Part 3)

- C ABI header in `cxx/include/`. Only POD types, pointers, integers cross.
- `extern "C"` symbols marked `noexcept` (matched on the prototype in the
  header — use `#ifdef __cplusplus` to keep the C side a plain decl).
- Compile flags `-std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra
  -Wpedantic` enforced via `#cgo CXXFLAGS` and (for standalone builds) the
  command lines above.
- No `<iostream>`, no exceptions, no RTTI.
- Internal C++ can use modern idioms freely (`constexpr`, `std::string_view`,
  `auto`, templates, ranges) — the discipline applies to the FFI boundary
  and the no-exceptions rule.
- doctest in `-fno-exceptions` mode: define
  `DOCTEST_CONFIG_NO_EXCEPTIONS_BUT_WITH_ALL_ASSERTS` before including
  `doctest.h`. Without it, `REQUIRE` macros fail to compile.

## doctest source

`third_party/doctest.h` is the upstream single-header release from
`https://raw.githubusercontent.com/doctest/doctest/master/doctest/doctest.h`
(checked in to avoid network fetches at build time).
