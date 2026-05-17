// similarity_cgo.cpp — cgo translation-unit shim.
//
// cgo only auto-discovers .cpp files in the package directory (not in
// subdirectories like cxx/). To keep the real source in cxx/similarity.cpp
// (the documented FFI layout in docs/p2p-plan/01-contracts.md, matched by
// p2p/cppexample/), this shim just #includes it as a single translation
// unit. No code lives here.
#include "cxx/similarity.cpp"
