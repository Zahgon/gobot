//go:build gocv
// +build gocv

package opencv

import (
	"image"

	"gocv.io/x/gocv"
)

var classifier *gocv.CascadeClassifier

func loadCascadeClassifier(haar string) *gocv.CascadeClassifier {
	_ = "STUB: not implemented"
	return nil
}

func DetectObjects(haar string, img gocv.Mat) []image.Rectangle {
	_ = "STUB: not implemented"
	return nil
}

func DrawRectangles(img gocv.Mat, rects []image.Rectangle, r int, g int, b int, thickness int) {
	_ = "STUB: not implemented"
	return
}
