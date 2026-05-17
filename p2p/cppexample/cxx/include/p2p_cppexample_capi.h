#ifndef P2P_CPPEXAMPLE_CAPI_H
#define P2P_CPPEXAMPLE_CAPI_H

#ifdef __cplusplus
extern "C" {
#endif

// Returns a pointer to a static-storage null-terminated string.
// The string lives for the lifetime of the process; caller must NOT free.
//
// In C++ this is declared noexcept (the build uses -fno-exceptions, so this
// is implicit, but we mark it for readers). C consumers see a plain
// declaration; the C language has no exception specifier.
#ifdef __cplusplus
const char* p2p_cppexample_version(void) noexcept;
#else
const char* p2p_cppexample_version(void);
#endif

#ifdef __cplusplus
}
#endif

#endif // P2P_CPPEXAMPLE_CAPI_H
