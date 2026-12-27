//go:build race

package pdfpages

// memoryLimit is wider under the race detector, whose shadow memory counts too. Only tests are built with it.
const (
	memoryLimit  = 6 << 30
	raceDetector = true
)
