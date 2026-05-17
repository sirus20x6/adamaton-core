# p2p/audit/cxx — C++23 hot path for the audit engine

This directory contains the C++ implementation of similarity scoring used by
the Go AuditEngine. cgo builds it inline at `go build` time; there is no
separate CMake step.

## Layout

```
cxx/
  include/p2p_audit_capi.h     # C ABI header (the contract)
  similarity.cpp               # C++23 implementation
  tests/similarity_test.cpp    # doctest unit tests
  third_party/doctest.h        # single-header test framework (vendored)
```

## Building inline (the normal path)

```
go test ./p2p/audit/...
go build ./p2p/audit/...
```

cgo picks up `similarity.cpp` automatically because of the `#cgo` directives
in `p2p/audit/similarity_cgo.go`. The compile flags are:

```
-std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic
```

## Building the standalone test binary (fast iteration)

The standalone binary avoids the cgo round-trip when you're iterating on
the math:

```
cd p2p/audit
g++ -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic \
    -I cxx/include -I cxx/third_party \
    cxx/similarity.cpp cxx/tests/similarity_test.cpp \
    -o /tmp/p2p_audit_similarity_test
/tmp/p2p_audit_similarity_test
```

## Style rules (Zig-discipline C++)

- No exceptions (`-fno-exceptions`). Errors via NaN sentinel returns.
- No RTTI (`-fno-rtti`).
- No `<iostream>`. Use `printf`/`fprintf`.
- No hidden allocations in hot paths.
- `[[nodiscard]]` on internal pure return values.
- `noexcept` on all public functions.
- Internal C++ may use modern idioms freely; constraints apply at the FFI
  boundary.

## FFI

Only POD types, pointers, and integers cross the C ABI. See `p2p_audit_capi.h`
for the signatures and `../similarity_cgo.go` for the Go side.

## SIMD (v1+)

The scalar loops in `similarity.cpp` are placeholders. v1+ plugs in
AVX2/AVX-512 via `<immintrin.h>` or `std::experimental::simd`. Keep the C
ABI stable when you do.
