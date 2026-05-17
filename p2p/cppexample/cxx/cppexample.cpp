// p2p/cppexample/cxx/cppexample.cpp
//
// Canonical cgo-scaffolding example for the p2p network's C++ hot paths.
// Trivial Version() function used to validate the build pipeline
// (cgo + C++23 + cross-compile to ARM64).
//
// Compile flags (enforced by callers / cgo):
//   -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic
//
// FFI discipline:
//   - No exceptions, no RTTI, no <iostream>.
//   - Public extern "C" symbols are noexcept (implicit under -fno-exceptions;
//     marked anyway for readers).
//   - Internal C++ can use modern idioms freely (constexpr, std::string_view,
//     auto, ...) so long as nothing escapes that violates the C ABI.

#include "p2p_cppexample_capi.h"

#include <string_view>

namespace p2p::cppexample {

// Semver-prefixed version tag. The "v0-bootstrap" suffix marks this as the
// initial scaffolding library shipped with Part 1 of the p2p plan.
inline constexpr std::string_view kVersion = "0.0.1-v0-bootstrap";

// Static-storage, null-terminated C string. constexpr guarantees a single
// constant pool entry; the literal lives for the lifetime of the process.
constexpr const char* version_cstr() noexcept {
    return "0.0.1-v0-bootstrap";
}

// Compile-time sanity check: keep the std::string_view and the C-string in sync.
static_assert(kVersion == std::string_view{version_cstr()},
              "kVersion and version_cstr() must agree");

} // namespace p2p::cppexample

extern "C" const char* p2p_cppexample_version(void) noexcept {
    return p2p::cppexample::version_cstr();
}
