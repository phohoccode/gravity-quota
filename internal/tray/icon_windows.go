//go:build windows

package tray

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	gdi32                  = syscall.NewLazyDLL("gdi32.dll")
	user32                 = syscall.NewLazyDLL("user32.dll")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap       = gdi32.NewProc("CreateBitmap")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procCreateIconIndirect = user32.NewProc("CreateIconIndirect")
	procDestroyIcon        = user32.NewProc("DestroyIcon")
)

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type rgba struct{ r, g, b, a uint8 }

func statusAccent(level StatusLevel) rgba {
	switch level {
	case StatusHealthy:
		return rgba{0xA6, 0xE3, 0xA1, 0xFF} // Catppuccin Green
	case StatusWarning:
		return rgba{0xF9, 0xE2, 0xAF, 0xFF} // Catppuccin Yellow
	case StatusCritical:
		return rgba{0xF3, 0x8B, 0xA8, 0xFF} // Catppuccin Red
	default:
		return rgba{0x93, 0x99, 0xB2, 0xFF} // Catppuccin Overlay2 / Gray
	}
}

// 5x7 bitmap glyphs for 'G' and 'Q', scaled 2x inside a 32x32 rounded badge.
var glyphG = [7]string{
	".###.",
	"#...#",
	"#....",
	"#.###",
	"#...#",
	"#...#",
	".###.",
}

var glyphQ = [7]string{
	".###.",
	"#...#",
	"#...#",
	"#...#",
	"#.#.#",
	"#..#.",
	".##.#",
}

// CreateStatusIcon renders a crisp 32x32 rounded badge with colored border and "GQ" letters
// into a Win32 HICON. Caller must release the returned handle with DestroyIcon.
func CreateStatusIcon(level StatusLevel) (uintptr, error) {
	const size = 32
	bi := bitmapInfo{
		Header: bitmapInfoHeader{
			Size:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			Width:    size,
			Height:   -size, // top-down DIB
			Planes:   1,
			BitCount: 32,
		},
	}

	var bits unsafe.Pointer
	hColor, _, err := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&bi)),
		0, // DIB_RGB_COLORS
		uintptr(unsafe.Pointer(&bits)),
		0, 0,
	)
	if hColor == 0 || bits == nil {
		return 0, fmt.Errorf("CreateDIBSection failed: %w", err)
	}
	defer procDeleteObject.Call(hColor)

	pixels := unsafe.Slice((*byte)(bits), size*size*4)
	accent := statusAccent(level)
	bg := rgba{0x1E, 0x1E, 0x2E, 0xFF} // Catppuccin Base

	setPixel := func(x, y int, c rgba) {
		if x < 0 || x >= size || y < 0 || y >= size {
			return
		}
		i := (y*size + x) * 4
		pixels[i+0] = c.b
		pixels[i+1] = c.g
		pixels[i+2] = c.r
		pixels[i+3] = c.a
	}

	// Draw rounded-square badge with 2px colored border.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if !inRoundedSquare(x, y, size, 6) {
				continue
			}
			if !inRoundedSquare(x-2, y-2, size-4, 4) {
				setPixel(x, y, accent)
			} else {
				setPixel(x, y, bg)
			}
		}
	}

	// Draw "G" at (5, 9) and "Q" at (17, 9), 2x2 pixels per glyph cell (10x14 each).
	drawGlyph := func(glyph [7]string, ox, oy int) {
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if glyph[row][col] == '#' {
					px := ox + col*2
					py := oy + row*2
					setPixel(px, py, accent)
					setPixel(px+1, py, accent)
					setPixel(px, py+1, accent)
					setPixel(px+1, py+1, accent)
				}
			}
		}
	}
	drawGlyph(glyphG, 5, 9)
	drawGlyph(glyphQ, 17, 9)

	// Monochrome mask bitmap (0 = opaque, uses alpha channel from 32-bit DIB on modern Windows).
	maskBytes := make([]byte, (size/8)*size)
	hMask, _, err := procCreateBitmap.Call(
		size, size, 1, 1,
		uintptr(unsafe.Pointer(&maskBytes[0])),
	)
	if hMask == 0 {
		return 0, fmt.Errorf("CreateBitmap failed: %w", err)
	}
	defer procDeleteObject.Call(hMask)

	ii := iconInfo{
		FIcon:    1,
		HbmMask:  hMask,
		HbmColor: hColor,
	}
	hIcon, _, err := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	if hIcon == 0 {
		return 0, fmt.Errorf("CreateIconIndirect failed: %w", err)
	}
	return hIcon, nil
}

// DestroyIcon frees a Win32 HICON returned by CreateStatusIcon.
func DestroyIcon(hIcon uintptr) {
	if hIcon != 0 {
		_, _, _ = procDestroyIcon.Call(hIcon)
	}
}

func inRoundedSquare(x, y, size, radius int) bool {
	if x < 0 || y < 0 || x >= size || y >= size {
		return false
	}
	if x >= radius && x < size-radius {
		return true
	}
	if y >= radius && y < size-radius {
		return true
	}
	cx := radius
	if x >= size-radius {
		cx = size - radius - 1
	}
	cy := radius
	if y >= size-radius {
		cy = size - radius - 1
	}
	dx := x - cx
	dy := y - cy
	return dx*dx+dy*dy <= radius*radius
}
