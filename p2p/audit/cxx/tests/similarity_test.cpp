// similarity_test.cpp — doctest cases for the C ABI in
// ../include/p2p_audit_capi.h, exercised against the implementation
// in ../similarity.cpp.
//
// Build standalone (no Go toolchain required):
//
//   g++ -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic
//       -I cxx/include -I cxx/third_party
//       cxx/similarity.cpp cxx/tests/similarity_test.cpp
//       -o /tmp/p2p_audit_similarity_test
//   /tmp/p2p_audit_similarity_test

#define DOCTEST_CONFIG_IMPLEMENT_WITH_MAIN
#include "../third_party/doctest.h"
#include "../include/p2p_audit_capi.h"
#include <cmath>

// --- p2p_cosine_similarity -------------------------------------------------

TEST_CASE("cosine: identical vectors -> 1.0") {
    float a[] = {1.0f, 2.0f, 3.0f, 4.0f};
    float b[] = {1.0f, 2.0f, 3.0f, 4.0f};
    CHECK(p2p_cosine_similarity(a, b, 4) == doctest::Approx(1.0));
}

TEST_CASE("cosine: scaled-identical vectors -> 1.0") {
    // A * positive scalar is still on the same ray, so cosine = 1.
    float a[] = {1.0f, 2.0f, 3.0f};
    float b[] = {2.5f, 5.0f, 7.5f};
    CHECK(p2p_cosine_similarity(a, b, 3) == doctest::Approx(1.0));
}

TEST_CASE("cosine: orthogonal vectors -> 0.0") {
    float a[] = {1.0f, 0.0f, 0.0f};
    float b[] = {0.0f, 1.0f, 0.0f};
    CHECK(p2p_cosine_similarity(a, b, 3) == doctest::Approx(0.0));
}

TEST_CASE("cosine: antiparallel vectors -> -1.0") {
    float a[] = { 1.0f,  2.0f,  3.0f};
    float b[] = {-1.0f, -2.0f, -3.0f};
    CHECK(p2p_cosine_similarity(a, b, 3) == doctest::Approx(-1.0));
}

TEST_CASE("cosine: small vectors len=1 and len=2") {
    // len=1, both nonzero, same sign -> 1.0
    {
        float a[] = {3.0f};
        float b[] = {0.5f};
        CHECK(p2p_cosine_similarity(a, b, 1) == doctest::Approx(1.0));
    }
    // len=1, opposite signs -> -1.0
    {
        float a[] = { 2.0f};
        float b[] = {-7.0f};
        CHECK(p2p_cosine_similarity(a, b, 1) == doctest::Approx(-1.0));
    }
    // len=2, 45-degree angle between (1,0) and (1,1) -> cos = 1/sqrt(2)
    {
        float a[] = {1.0f, 0.0f};
        float b[] = {1.0f, 1.0f};
        CHECK(p2p_cosine_similarity(a, b, 2) ==
              doctest::Approx(1.0 / std::sqrt(2.0)));
    }
}

TEST_CASE("cosine: NaN on null pointers") {
    float a[] = {1.0f, 2.0f, 3.0f};
    CHECK(std::isnan(p2p_cosine_similarity(nullptr, a, 3)));
    CHECK(std::isnan(p2p_cosine_similarity(a, nullptr, 3)));
    CHECK(std::isnan(p2p_cosine_similarity(nullptr, nullptr, 3)));
}

TEST_CASE("cosine: NaN on len <= 0") {
    float a[] = {1.0f};
    float b[] = {1.0f};
    CHECK(std::isnan(p2p_cosine_similarity(a, b, 0)));
    CHECK(std::isnan(p2p_cosine_similarity(a, b, -1)));
    CHECK(std::isnan(p2p_cosine_similarity(a, b, -100)));
}

TEST_CASE("cosine: NaN on zero-norm vector") {
    float zeros[] = {0.0f, 0.0f, 0.0f};
    float nonzero[] = {1.0f, 2.0f, 3.0f};
    CHECK(std::isnan(p2p_cosine_similarity(zeros, nonzero, 3)));
    CHECK(std::isnan(p2p_cosine_similarity(nonzero, zeros, 3)));
    CHECK(std::isnan(p2p_cosine_similarity(zeros, zeros, 3)));
}

// --- p2p_kendall_tau -------------------------------------------------------

TEST_CASE("kendall: identical rankings -> 1.0") {
    int a[] = {1, 2, 3, 4, 5};
    int b[] = {1, 2, 3, 4, 5};
    CHECK(p2p_kendall_tau(a, b, 5) == doctest::Approx(1.0));
}

TEST_CASE("kendall: reverse rankings -> -1.0") {
    int a[] = {1, 2, 3, 4, 5};
    int b[] = {5, 4, 3, 2, 1};
    CHECK(p2p_kendall_tau(a, b, 5) == doctest::Approx(-1.0));
}

// The four reference values below were produced with scipy.stats.kendalltau
// on this exact machine via:
//   python3 -c "from scipy.stats import kendalltau; print(kendalltau(a, b))"
// using each (a, b) literally as given in the test case.
TEST_CASE("kendall: matches scipy reference values (no ties)") {
    // Case A — scipy.stats.kendalltau docstring example.
    // a = [3,1,4,1,5,9,2,6], b = [2,7,1,8,2,8,1,8]
    // (Both vectors contain duplicates so this also exercises ties.)
    // scipy: 0.16051447078102563
    int a1[] = {3, 1, 4, 1, 5, 9, 2, 6};
    int b1[] = {2, 7, 1, 8, 2, 8, 1, 8};
    CHECK(p2p_kendall_tau(a1, b1, 8) ==
          doctest::Approx(0.16051447078102563).epsilon(1e-12));

    // Case B — strictly increasing on the left, one swap on the right.
    // a = [1,2,3,4,5], b = [1,3,2,5,4]
    // 8 concordant, 2 discordant out of 10 pairs -> (8-2)/10 = 0.6
    // scipy: 0.6
    int a2[] = {1, 2, 3, 4, 5};
    int b2[] = {1, 3, 2, 5, 4};
    CHECK(p2p_kendall_tau(a2, b2, 5) ==
          doctest::Approx(0.6).epsilon(1e-12));
}

TEST_CASE("kendall: matches scipy reference values (with ties)") {
    // Case C — ties on x only, no ties on y.
    // a = [1,2,2,3,4], b = [1,2,3,4,5]
    // scipy: 0.9486832980505138 (= 9 / sqrt(9 * 10))
    int a3[] = {1, 2, 2, 3, 4};
    int b3[] = {1, 2, 3, 4, 5};
    CHECK(p2p_kendall_tau(a3, b3, 5) ==
          doctest::Approx(0.9486832980505138).epsilon(1e-12));

    // Case D — ties on both sides, 7 elements.
    // a = [10,20,20,30,40,40,50], b = [15,25,15,25,35,45,35]
    // scipy: 0.7570332986102252
    int a4[] = {10, 20, 20, 30, 40, 40, 50};
    int b4[] = {15, 25, 15, 25, 35, 45, 35};
    CHECK(p2p_kendall_tau(a4, b4, 7) ==
          doctest::Approx(0.7570332986102252).epsilon(1e-12));
}

TEST_CASE("kendall: NaN on null pointers") {
    int a[] = {1, 2, 3};
    CHECK(std::isnan(p2p_kendall_tau(nullptr, a, 3)));
    CHECK(std::isnan(p2p_kendall_tau(a, nullptr, 3)));
    CHECK(std::isnan(p2p_kendall_tau(nullptr, nullptr, 3)));
}

TEST_CASE("kendall: NaN on len <= 1") {
    int a[] = {1, 2};
    int b[] = {1, 2};
    CHECK(std::isnan(p2p_kendall_tau(a, b, 0)));
    CHECK(std::isnan(p2p_kendall_tau(a, b, 1)));
    CHECK(std::isnan(p2p_kendall_tau(a, b, -3)));
}

TEST_CASE("kendall: NaN when tau-b denominator is zero") {
    // x is entirely tied -> Tx is the only contributor and C=D=0,
    // so (C+D+Tx) is positive but (C+D+Ty)=0 -> denom = 0.
    int a[] = {7, 7, 7, 7};
    int b[] = {1, 2, 3, 4};
    CHECK(std::isnan(p2p_kendall_tau(a, b, 4)));
    // And the symmetric case.
    CHECK(std::isnan(p2p_kendall_tau(b, a, 4)));
}

// --- large inputs ----------------------------------------------------------

TEST_CASE("cosine: len=10000 generated vectors stay in [-1, 1]") {
    constexpr int N = 10000;
    static float a[N];
    static float b[N];
    for (int i = 0; i < N; ++i) {
        a[i] = std::sin(static_cast<float>(i) * 0.01f);
        b[i] = std::cos(static_cast<float>(i) * 0.01f);
    }
    const double cos_ab = p2p_cosine_similarity(a, b, N);
    CHECK(std::isfinite(cos_ab));
    CHECK(cos_ab >= -1.0 - 1e-9);
    CHECK(cos_ab <=  1.0 + 1e-9);

    // Self-similarity at the same len must round-trip to 1.0.
    const double cos_aa = p2p_cosine_similarity(a, a, N);
    CHECK(cos_aa == doctest::Approx(1.0).epsilon(1e-9));
}

TEST_CASE("kendall: len=10000 generated rankings stay in [-1, 1]") {
    // Build two rankings that are correlated but not identical. The
    // body of the test is just that the O(n^2) accumulator doesn't
    // overflow and the answer is finite and in range.
    constexpr int N = 10000;
    static int ra[N];
    static int rb[N];
    for (int i = 0; i < N; ++i) {
        ra[i] = i;
        // rb is ra with adjacent pairs swapped.
        rb[i] = (i % 2 == 0) ? (i + 1) : (i - 1);
    }
    const double tau = p2p_kendall_tau(ra, rb, N);
    CHECK(std::isfinite(tau));
    CHECK(tau >= -1.0 - 1e-9);
    CHECK(tau <=  1.0 + 1e-9);
}
