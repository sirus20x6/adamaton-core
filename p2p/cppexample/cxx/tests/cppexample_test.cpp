// Build with -fno-exceptions; doctest needs this flag to compile its REQUIRE
// macros without throwing. With it, a failed REQUIRE simply aborts.
#define DOCTEST_CONFIG_NO_EXCEPTIONS_BUT_WITH_ALL_ASSERTS
#define DOCTEST_CONFIG_IMPLEMENT_WITH_MAIN
#include "../third_party/doctest.h"
#include "../include/p2p_cppexample_capi.h"
#include <cstring>
#include <cctype>

TEST_CASE("version is non-empty and version-like") {
    const char* v = p2p_cppexample_version();
    REQUIRE(v != nullptr);
    CHECK(std::strlen(v) > 0);
    // Must start with a digit (semver-like format)
    CHECK(std::isdigit(static_cast<unsigned char>(v[0])));
}

TEST_CASE("version is stable across calls") {
    const char* a = p2p_cppexample_version();
    const char* b = p2p_cppexample_version();
    REQUIRE(a != nullptr);
    REQUIRE(b != nullptr);
    // Same static storage, so pointers must compare equal.
    CHECK(a == b);
    CHECK(std::strcmp(a, b) == 0);
}
