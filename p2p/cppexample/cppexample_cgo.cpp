// cppexample_cgo.cpp — cgo translation-unit shim.
//
// cgo only auto-discovers .cpp files in the package directory (not in
// subdirectories like cxx/). To keep the real source in cxx/cppexample.cpp
// (the documented FFI layout in 01-contracts.md), this shim just #includes
// it as a single translation unit. No code lives here.
//
// If you want to switch to Layout B (a single .cpp directly in the package
// dir), delete this shim, move cxx/cppexample.cpp here, and update the
// standalone-build command in cxx/README.md.
#include "cxx/cppexample.cpp"
