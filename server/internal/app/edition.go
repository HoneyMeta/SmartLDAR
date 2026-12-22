//go:build !pro

package app

// Edition is "open" for the AGPL edition and "commercial" for the commercial edition (built
// with -tags pro). See docs/editions.md.
const Edition = "open"
