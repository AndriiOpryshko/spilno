//go:build !race

package pdfpages

// memoryLimit is what one child may hold. A 20 MB scan needs a fraction of it.
const (
	memoryLimit  = 768 << 20
	raceDetector = false
)
