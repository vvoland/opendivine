// SPDX-License-Identifier: GPL-3.0-only

// Package roofs reads the compiled building overlays in static/imagelists.
package roofs

import (
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
)

// Roof is one placement. Multiple placements can share an image.
type Roof struct {
	Bounds image.Rectangle
	path   string
	offset int64
}

var errInvalid = errors.New("invalid compiled roof")

// Load reads the placement table and the small directory at the front of
// roofs.000. The image data is only needed when the roof comes into view.
func Load(dir string, world int) ([]Roof, error) {
	data, err := os.ReadFile(filepath.Join(dir, "roofs.dat"))
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, "roofs.000")

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var count uint32
	if err := binary.Read(f, binary.LittleEndian, &count); err != nil {
		return nil, err
	}

	if len(data) < 4 || count > binary.LittleEndian.Uint32(data) || count > uint32(len(data)/48) {
		return nil, errInvalid
	}

	offsets := make(map[[2]uint32]int64)

	for range count {
		var entry [3]uint32
		if err := binary.Read(f, binary.LittleEndian, &entry); err != nil {
			return nil, err
		}

		offsets[[2]uint32{entry[1], entry[2]}] = int64(entry[0])
	}

	var placements []Roof

	n := binary.LittleEndian.Uint32(data)
	data = data[4:]

	for range n {
		var r [12]uint32
		if _, err := binary.Decode(data, binary.LittleEndian, &r); err != nil {
			return nil, err
		}
		// Both depth-cut counts precede the two arrays (0x590c30).
		size := 48 + 4*(uint64(r[10])+uint64(r[11]))
		if size > uint64(len(data)) {
			return nil, errInvalid
		}

		data = data[size:]

		if int(r[7]) != world {
			continue
		}

		offset, ok := offsets[[2]uint32{r[0], r[1]}]
		if !ok {
			return nil, errInvalid
		}

		origin := image.Pt(int(int32(r[4])), int(int32(r[5])))
		sizePx := image.Pt(int(r[8]), int(r[9]))
		placements = append(placements, Roof{Bounds: image.Rectangle{Min: origin, Max: origin.Add(sizePx)}, path: path, offset: offset})
	}

	return placements, nil
}

// Image expands the chained image's sparse rows of RGB565 pixels.
func (r Roof) Image() (*image.NRGBA, error) {
	f, err := os.Open(r.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if _, err := f.Seek(r.offset, io.SeekStart); err != nil {
		return nil, err
	}

	var header [7]uint32
	if err := binary.Read(f, binary.LittleEndian, &header); err != nil {
		return nil, err
	}

	w, h := header[5], header[6]
	if w == 0 || h == 0 || w > 8192 || h > 8192 || uint64(w)*uint64(h) > 16<<20 || r.Bounds.Size() != image.Pt(int(w), int(h)) {
		return nil, errInvalid
	}

	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))

	var buf []byte

	for range header[2] {
		var pos [3]uint32
		if err := binary.Read(f, binary.LittleEndian, &pos); err != nil {
			return nil, err
		}

		if pos[2] < 12 || pos[2] > 64<<10 || pos[0] >= w || pos[1] >= h {
			return nil, errInvalid
		}

		if cap(buf) < int(pos[2]) {
			buf = make([]byte, pos[2])
		}

		// The block length includes its own word; offsets are relative to it.
		block := buf[:pos[2]]
		if _, err := io.ReadFull(f, block[4:]); err != nil {
			return nil, err
		}

		if !decodeBlock(img, int(pos[0]), int(pos[1]), block) {
			return nil, errInvalid
		}
	}

	return img, nil
}

func decodeBlock(img *image.NRGBA, x, y int, b []byte) bool {
	le := binary.LittleEndian
	offset := int(le.Uint32(b[4:]))

	width, height := int(le.Uint16(b[8:])), int(le.Uint16(b[10:]))
	if offset < 12 || offset > len(b) || x+width > img.Rect.Dx() || y+height > img.Rect.Dy() {
		return false
	}

	rows, pixels := b[12:offset], b[offset:]
	for row := range height {
		if len(rows) < 8 {
			return false
		}

		runs := int(le.Uint16(rows))

		start := int(le.Uint32(rows[2:]))
		if len(rows) < 8+4*runs {
			return false
		}

		for i := range runs {
			run := rows[6+i*4:]

			left, n := int(le.Uint16(run)), int(le.Uint16(run[2:]))
			if left+n > width || start+2*n > len(pixels) {
				return false
			}

			dst := img.PixOffset(x+left, y+row)

			for range n {
				v := le.Uint16(pixels[start:])
				red, green, blue := byte(v>>11), byte(v>>5&63), byte(v&31)
				img.Pix[dst], img.Pix[dst+1], img.Pix[dst+2], img.Pix[dst+3] = red<<3|red>>2, green<<2|green>>4, blue<<3|blue>>2, 255
				start += 2
				dst += 4
			}
		}

		rows = rows[8+4*runs:]
	}

	return len(rows) == 0
}
