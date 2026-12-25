package cmd

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"testing"

	imageutil "github.com/pjkaufman/go-go-gadgets/pkg/image"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type processImageTestCase struct {
	file              string
	data              []byte
	removeExif        bool
	width             int
	expectedUnchanged bool
	expectedPngWidth  int
	expectedError     error
	expectedErrorText string
}

func TestProcessImage(t *testing.T) {
	t.Parallel()

	inputImage := stdimage.NewRGBA(stdimage.Rect(0, 0, 2, 2))
	inputImage.Set(0, 0, color.White)

	var pngData bytes.Buffer
	require.NoError(t, png.Encode(&pngData, inputImage))

	testCases := map[string]processImageTestCase{
		"leaves data unchanged when operations are not requested": {
			file:              "image.jpg",
			data:              []byte("not an image"),
			expectedUnchanged: true,
		},
		"recognizes uppercase PNG extensions when resizing": {
			file:             "image.PNG",
			data:             pngData.Bytes(),
			width:            1,
			expectedPngWidth: 1,
		},
		"removes EXIF only when requested": {
			file:          "image.PNG",
			data:          []byte("not a PNG"),
			removeExif:    true,
			expectedError: imageutil.ErrNotPng,
		},
		"rejects negative widths": {
			file:              "image.jpg",
			data:              []byte("not an image"),
			width:             -1,
			expectedErrorText: "width must be greater than zero",
		},
	}

	for name, test := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := processImage(test.file, test.data, test.removeExif, test.width, defaultQuality)
			if test.expectedError != nil {
				require.ErrorIs(t, err, test.expectedError)
				return
			}
			if test.expectedErrorText != "" {
				require.ErrorContains(t, err, test.expectedErrorText)
				return
			}
			require.NoError(t, err)

			if test.expectedUnchanged {
				assert.Equal(t, test.data, got, "image data should remain unchanged")
			}

			if test.expectedPngWidth > 0 {
				resized, err := png.Decode(bytes.NewReader(got))
				require.NoError(t, err)
				assert.Equal(t, test.expectedPngWidth, resized.Bounds().Dx())
			}
		})
	}
}
