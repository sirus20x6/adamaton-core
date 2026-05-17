// Package cppexample is the canonical cgo scaffolding pattern for the p2p
// network's C++ hot paths. Part 3's audit similarity library follows this
// exact pattern. See cxx/README.md for build details.
package cppexample

// Version returns the build-version string baked into the C++ side.
// The string is owned by the C++ library (static storage); we copy into a
// Go string at the FFI boundary.
func Version() string { return versionFromCxx() }
