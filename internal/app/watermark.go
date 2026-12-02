package app

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/gif"
	_ "image/png"
	"strings"
)

// A tiny embedded 5x7 bitmap font keeps watermarking dependency-free.
var watermarkGlyphs = map[rune][7]uint8{
	'A': {14, 17, 17, 31, 17, 17, 17},
	'E': {31, 16, 16, 30, 16, 16, 31},
	'F': {31, 16, 16, 30, 16, 16, 16},
	'M': {17, 27, 21, 21, 17, 17, 17},
	'R': {30, 17, 17, 30, 20, 18, 17},
	'0': {14, 17, 19, 21, 25, 17, 14},
	'1': {4, 12, 4, 4, 4, 4, 14},
	'2': {14, 17, 1, 2, 4, 8, 31},
	'3': {30, 1, 1, 14, 1, 1, 30},
	'4': {2, 6, 10, 18, 31, 2, 2},
	'5': {31, 16, 16, 30, 1, 1, 30},
	'6': {14, 16, 16, 30, 17, 17, 14},
	'7': {31, 1, 2, 4, 8, 8, 8},
	'8': {14, 17, 17, 14, 17, 17, 14},
	'9': {14, 17, 17, 15, 1, 1, 14},
	' ': {},
}

func (a *App) publicWatermarkedThumbnail(entry thumbEntry, assetID string) thumbEntry {
	key := entry.key + ":public-watermark"
	if cached, ok := a.thumbs.get(key); ok {
		return cached
	}
	value, err, _ := a.thumbs.group.Do(key, func() (any, error) {
		if cached, ok := a.thumbs.get(key); ok {
			return cached, nil
		}
		data, contentType, err := watermarkThumbnail(entry.data, assetID)
		if err != nil {
			// The original file is still protected: this fallback is only the
			// bounded Google Drive thumbnail, never the source image.
			return entry, nil
		}
		result := thumbEntry{
			key: key, data: data, contentType: contentType, expires: entry.expires,
		}
		a.thumbs.put(result)
		return result, nil
	})
	if err == nil {
		if result, ok := value.(thumbEntry); ok {
			return result
		}
	}
	return entry
}

func watermarkThumbnail(data []byte, assetID string) ([]byte, string, error) {
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width < 120 || height < 60 || width > 6000 || height > 6000 || int64(width)*int64(height) > 8_000_000 {
		return nil, "", image.ErrFormat
	}

	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), source, bounds.Min, draw.Over)

	identifier := strings.ToUpper(strings.ReplaceAll(assetID, "-", ""))
	if len(identifier) > 8 {
		identifier = identifier[:8]
	}
	label := "FRAME"
	if width >= 240 {
		label += " " + identifier
	}
	textWidth := len(label) * 12
	stepY := height / 3
	if stepY < 64 {
		stepY = 64
	}
	for y := stepY; y < height-10; y += stepY {
		startX := 16
		if (y/stepY)%2 == 0 {
			startX = width / 3
		}
		for x := startX; x+textWidth < width-8; x += textWidth + 32 {
			drawWatermarkText(canvas, x, y, label)
		}
	}

	var output bytes.Buffer
	if err := jpeg.Encode(&output, canvas, &jpeg.Options{Quality: 82}); err != nil {
		return nil, "", err
	}
	return output.Bytes(), "image/jpeg", nil
}

func drawWatermarkText(dst *image.RGBA, x, y int, value string) {
	const scale = 2
	for _, character := range value {
		glyph := watermarkGlyphs[character]
		for row, mask := range glyph {
			for column := 0; column < 5; column++ {
				if mask&(1<<(4-column)) == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						px, py := x+column*scale+dx, y+row*scale+dy
						blendWatermarkPixel(dst, px+1, py+1, color.RGBA{A: 90})
						blendWatermarkPixel(dst, px, py, color.RGBA{R: 255, G: 255, B: 255, A: 105})
					}
				}
			}
		}
		x += 5 * scale + scale
	}
}

func blendWatermarkPixel(dst *image.RGBA, x, y int, foreground color.RGBA) {
	if !image.Pt(x, y).In(dst.Bounds()) {
		return
	}
	background := dst.RGBAAt(x, y)
	alpha := uint32(foreground.A)
	inverse := uint32(255) - alpha
	dst.SetRGBA(x, y, color.RGBA{
		R: uint8((uint32(foreground.R)*alpha + uint32(background.R)*inverse) / 255),
		G: uint8((uint32(foreground.G)*alpha + uint32(background.G)*inverse) / 255),
		B: uint8((uint32(foreground.B)*alpha + uint32(background.B)*inverse) / 255),
		A: 255,
	})
}
