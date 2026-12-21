// Command icon rasterizes two offset terminal arrows into a PNG-compressed ICO.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func arrow(x, y float64) bool {
	return (x >= 19 && x <= 72 && math.Abs(y-34) <= 5) || (x >= 55 && math.Abs(x+math.Abs(y-34)-76) <= 7)
}
func main() {
	sizes := []int{16, 20, 24, 32, 40, 48, 64, 128, 256}
	var header, body bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&header, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	write([3]uint16{0, 1, uint16(len(sizes))})
	for _, n := range sizes {
		img := image.NewNRGBA(image.Rect(0, 0, n, n))
		for j := range n {
			for i := range n {
				var count, ink int
				for a := range 4 {
					for b := range 4 {
						x, y := 100*(float64(i)+(float64(a)+.5)/4)/float64(n), 100*(float64(j)+(float64(b)+.5)/4)/float64(n)
						if math.Hypot(math.Max(0, math.Abs(x-50)-26), math.Max(0, math.Abs(y-50)-26)) > 23 {
							continue
						}
						count++
						if arrow(x, y) || arrow(100-x, 100-y) {
							ink++
						}
					}
				}
				if count > 0 {
					t := float64(i+j) / float64(n*2)
					mix := func(c float64) uint8 { return uint8(c + (255-c)*float64(ink)/float64(count)) }
					img.SetNRGBA(i, j, color.NRGBA{mix(62 + 78*t), mix(91 - 39*t), mix(245 - 9*t), uint8(255 * count / 16)})
				}
			}
		}
		start := body.Len()
		if err := png.Encode(&body, img); err != nil {
			panic(err)
		}
		write([4]byte{byte(n), byte(n), 0, 0})
		write([2]uint16{1, 32})
		write(uint32(body.Len() - start))
		write(uint32(6 + 16*len(sizes) + start))
	}
	if err := os.WriteFile("assets/CodexSwitch.ico", append(header.Bytes(), body.Bytes()...), 0644); err != nil {
		panic(err)
	}
}
