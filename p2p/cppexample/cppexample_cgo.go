package cppexample

/*
#cgo CXXFLAGS: -std=c++23 -fno-exceptions -fno-rtti -O3 -Wall -Wextra -Wpedantic
#cgo CPPFLAGS: -I${SRCDIR}/cxx/include
#include "p2p_cppexample_capi.h"
*/
import "C"

// versionFromCxx wraps the C ABI call. The returned C string lives in static
// storage on the C++ side; C.GoString copies it into a Go-managed string.
func versionFromCxx() string {
	return C.GoString(C.p2p_cppexample_version())
}
