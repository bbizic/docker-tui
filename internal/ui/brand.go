package ui

import (
	"bytes"
	_ "embed"
	"image/color"
	"image/png"
	"strings"

	"charm.land/lipgloss/v2"
)

// The PNG is generated from assets/terminal-mark.svg and ships inside the binary.
// Braille provides eight colored subpixels per cell without terminal image protocols.
//
//go:embed brand.png
var brandPNG []byte

var largeBrand = renderBrand(44, 7)
var compactBrand = renderBrand(24, 3)

func renderBrand(width, height int) []string {
	img, err := png.Decode(bytes.NewReader(brandPNG))
	if err != nil {
		panic("invalid embedded terminal logo: " + err.Error())
	}
	dots := [4][2]rune{{1, 8}, {2, 16}, {4, 32}, {64, 128}}
	lines := make([]string, height)
	for y := 0; y < height; y++ {
		var line strings.Builder
		for x := 0; x < width; x++ {
			var bits rune
			var red, green, blue, count int
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					px := (x*2 + dx) * img.Bounds().Dx() / (width * 2)
					py := (y*4 + dy) * img.Bounds().Dy() / (height * 4)
					pixel := color.NRGBAModel.Convert(img.At(px, py)).(color.NRGBA)
					if pixel.A < 100 {
						continue
					}
					bits |= dots[dy][dx]
					red, green, blue, count = red+int(pixel.R), green+int(pixel.G), blue+int(pixel.B), count+1
				}
			}
			if count == 0 {
				line.WriteString(baseStyle.Render(" "))
				continue
			}
			tint := color.RGBA{R: uint8(red / count), G: uint8(green / count), B: uint8(blue / count), A: 255}
			line.WriteString(lipgloss.NewStyle().Foreground(tint).Background(background).Render(string(0x2800 + bits)))
		}
		lines[y] = line.String()
	}
	return lines
}

func (m *Model) brandSize() (width, height int) {
	if m.screen != "resources" {
		return 0, 0
	}
	if m.width >= 116 && m.height >= 28 {
		return 44, 8
	}
	if m.height >= 22 {
		return 24, 4
	}
	return 0, 0
}

func (m *Model) navigationHeight() int {
	_, height := m.brandSize()
	if height == 8 {
		return 8
	}
	if height == 4 {
		return 6
	}
	return 4
}

func (m *Model) tabRow() int {
	_, height := m.brandSize()
	if height == 4 {
		return 4
	}
	return 2
}

func brandLines(width int) []string {
	art := largeBrand
	if width == 24 {
		art = compactBrand
	}
	lines := append([]string(nil), art...)
	wordmark := "D O C K E R  /  T U I"
	padding := strings.Repeat(" ", max(0, (width-len(wordmark))/2))
	return append(lines, accentStyle.Render(fit(padding+wordmark, width)))
}
