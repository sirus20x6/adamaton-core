// similarity.cpp — implementations for the C ABI declared in
// include/p2p_audit_capi.h. Compiled with:
//
//   -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic
//
// Style is "Zig-discipline C++" per docs/p2p-plan/01-contracts.md:
// no exceptions, no RTTI, no <iostream>, no hidden allocation in hot
// paths, sentinel-based error returns, `noexcept` on every public
// function, `[[nodiscard]]` on internal helpers.
//
// All public C ABI functions are pure and reentrant. They only read
// from caller-owned buffers and return a single scalar.

// Path is relative to the directory of *this* source file, even when
// this file is `#include`d from p2p/audit/similarity_cgo.cpp by cgo:
// gcc/clang resolve `#include "..."` against the directory of the file
// containing the directive, not the outermost includer. The form below
// therefore works for the standalone build, the cgo build, and clangd
// (no `-I` flag required for it to resolve).
#include "include/p2p_audit_capi.h"

#include <cmath>
#include <cstddef>
#include <limits>

namespace {

// quiet_nan: shorthand for the IEEE-754 quiet NaN we use as the
// "invalid input" sentinel on every double-returning entry point. A
// helper keeps the call sites uniform and self-documenting.
[[nodiscard]] constexpr double quiet_nan() noexcept {
    return std::numeric_limits<double>::quiet_NaN();
}

// dot_and_norms accumulates the dot product and the two squared L2
// norms of `a` and `b` in a single pass.  All accumulation is done in
// `double` to keep the running sums well clear of f32 rounding error
// even at len = 10000 (with unit-magnitude elements, the dot grows to
// roughly len ~ 1e4 and the f64 mantissa has 52 bits, so the relative
// error stays around 1e-12).
struct DotAndNorms {
    double dot;
    double norm_a_sq;
    double norm_b_sq;
};

[[nodiscard]] DotAndNorms dot_and_norms(const float* a, const float* b,
                                       std::size_t n) noexcept {
    DotAndNorms r{0.0, 0.0, 0.0};
    for (std::size_t i = 0; i < n; ++i) {
        const double ai = static_cast<double>(a[i]);
        const double bi = static_cast<double>(b[i]);
        r.dot       += ai * bi;
        r.norm_a_sq += ai * ai;
        r.norm_b_sq += bi * bi;
    }
    return r;
}

// kendall_counts walks every (i < j) pair once and tallies the four
// totals tau-b needs:
//   C  — concordant pairs   (sign(da)==sign(db), neither zero)
//   D  — discordant pairs   (sign(da)!=sign(db), neither zero)
//   Tx — tied in x only     (da==0, db!=0)
//   Ty — tied in y only     (da!=0, db==0)
// Pairs tied in both (da==0 && db==0) contribute to neither C/D nor
// Tx/Ty; they cancel out of tau-b. The denominator
//   sqrt((C+D+Tx) * (C+D+Ty))
// is computed by the caller.
struct KendallCounts {
    long long concordant;
    long long discordant;
    long long ties_x;
    long long ties_y;
};

[[nodiscard]] KendallCounts kendall_counts(const int* ra, const int* rb,
                                           std::size_t n) noexcept {
    KendallCounts k{0, 0, 0, 0};
    for (std::size_t i = 0; i < n; ++i) {
        for (std::size_t j = i + 1; j < n; ++j) {
            // Use 64-bit arithmetic for the differences. int32 - int32
            // can overflow 32-bit signed; widening to long long before
            // subtraction sidesteps it.
            const long long da = static_cast<long long>(ra[i]) -
                                 static_cast<long long>(ra[j]);
            const long long db = static_cast<long long>(rb[i]) -
                                 static_cast<long long>(rb[j]);
            if (da == 0 && db == 0) {
                // Tied in both — contributes to neither numerator nor
                // either tau-b denominator term.
                continue;
            }
            if (da == 0) {
                ++k.ties_x;
                continue;
            }
            if (db == 0) {
                ++k.ties_y;
                continue;
            }
            // Sign-only comparison avoids any overflow from da*db on
            // wide ranges.
            const bool same_sign = (da > 0) == (db > 0);
            if (same_sign) {
                ++k.concordant;
            } else {
                ++k.discordant;
            }
        }
    }
    return k;
}

}  // namespace

// NOTE: the C ABI header declares these without `noexcept`. The header
// is the contract with the Go cgo wrapper (Subagent B) and we do not
// edit it here; matching the declaration's exception-spec is required
// under -Wpedantic. With `-fno-exceptions` in force the functions
// cannot throw regardless, so the practical guarantee is preserved.
extern "C" double p2p_cosine_similarity(const float* a, const float* b,
                                        int len) {
    if (a == nullptr || b == nullptr || len <= 0) {
        return quiet_nan();
    }
    const std::size_t n = static_cast<std::size_t>(len);
    const auto sums = dot_and_norms(a, b, n);
    if (sums.norm_a_sq == 0.0 || sums.norm_b_sq == 0.0) {
        return quiet_nan();
    }
    const double denom = std::sqrt(sums.norm_a_sq) * std::sqrt(sums.norm_b_sq);
    // denom is strictly positive here: both squared norms are > 0 and
    // sqrt of a positive finite is positive finite. No further guard
    // needed for division.
    return sums.dot / denom;
}

extern "C" double p2p_kendall_tau(const int* rank_a, const int* rank_b,
                                  int len) {
    if (rank_a == nullptr || rank_b == nullptr || len <= 1) {
        return quiet_nan();
    }
    const std::size_t n = static_cast<std::size_t>(len);
    const auto k = kendall_counts(rank_a, rank_b, n);
    const double cd  = static_cast<double>(k.concordant + k.discordant);
    const double dx  = cd + static_cast<double>(k.ties_x);
    const double dy  = cd + static_cast<double>(k.ties_y);
    const double denom = std::sqrt(dx * dy);
    if (denom == 0.0) {
        // One side is entirely tied (or the only differing pairs are
        // tied in both). tau-b is undefined.
        return quiet_nan();
    }
    const double num = static_cast<double>(k.concordant - k.discordant);
    return num / denom;
}
