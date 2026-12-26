package web

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"runtime/debug"
	"sync"
	"time"

	"golang.org/x/image/draw"
)

const (
	maxPixels = 25_000_000 // the page makes larger ones smaller first. The worst JPEG takes 21 bytes for each pixel to open
	photoSide = 1400       // the size the prompt was tested with
	thumbSide = 640        // sharp in the overview, two columns on a phone
)

var errNotPhoto = errors.New("not a readable JPEG or PNG")

// One decode at a time: the server gives the app 768 MB.
var decoding sync.Mutex

// shrink decodes an untrusted upload and encodes it again as a photo and a thumbnail.
// Nothing but pixels survives, so metadata such as the GPS position is gone.
func shrink(upload []byte) (photo, thumb []byte, err error) {
	decoding.Lock()
	defer decoding.Unlock()
	defer debug.FreeOSMemory() // or the next large photo comes on top of this one, and the server kills the app

	// Check the size before decoding: a small file can claim to be enormous.
	size, format, err := image.DecodeConfig(bytes.NewReader(upload))
	if err != nil || (format != "jpeg" && format != "png") || size.Width < 1 || size.Height < 1 || size.Width > maxPixels/size.Height {
		return nil, nil, errNotPhoto
	}
	src, _, err := image.Decode(bytes.NewReader(upload))
	if err != nil {
		return nil, nil, errNotPhoto
	}
	large := turn(scale(src, photoSide), orientation(upload))
	if photo, err = encode(large, 90); err != nil {
		return nil, nil, err
	}
	thumb, err = encode(scale(large, thumbSide), 80)
	return photo, thumb, err
}

// orientation is the EXIF rotation flag (1 to 8) of a JPEG. Anything missing or broken gives 1, upright.
func orientation(upload []byte) int {
	tiff, order, start := exif(upload)
	if value := entry(tiff, order, start, 0x0112); value != nil {
		if flag := int(order.Uint16(value)); flag >= 1 && flag <= 8 {
			return flag
		}
	}
	return 1
}

// taken is when the camera says that a JPEG was taken, by the clock on the wall. Anything missing or broken gives the zero time.
func taken(upload []byte) time.Time {
	tiff, order, start := exif(upload)
	camera := entry(tiff, order, start, 0x8769) // a second directory, with what the camera knows
	if camera == nil {
		return time.Time{}
	}
	value := entry(tiff, order, int64(order.Uint32(camera)), 0x9003)
	if value == nil {
		return time.Time{}
	}
	const layout = "2006:01:02 15:04:05"
	at := int64(order.Uint32(value))
	if at+int64(len(layout)) > int64(len(tiff)) {
		return time.Time{}
	}
	t, _ := time.ParseInLocation(layout, string(tiff[at:at+int64(len(layout))]), time.Local)
	return t
}

// exif finds the metadata of a JPEG, and where its first directory starts. Without metadata tiff is empty.
func exif(upload []byte) (tiff []byte, order binary.ByteOrder, start int64) {
	if !bytes.HasPrefix(upload, []byte{0xff, 0xd8}) {
		return nil, nil, 0
	}
	// Each segment is ff, a type, and a length that counts itself. The pixels start at ffda.
	for rest := upload[2:]; len(rest) >= 4 && rest[0] == 0xff && rest[1] != 0xda; {
		end := 2 + int(binary.BigEndian.Uint16(rest[2:]))
		if end < 4 || end > len(rest) {
			break
		}
		if tiff, ok := bytes.CutPrefix(rest[4:end], []byte("Exif\x00\x00")); ok && rest[1] == 0xe1 {
			if len(tiff) < 8 {
				break
			}
			order = binary.BigEndian
			if bytes.HasPrefix(tiff, []byte("II")) {
				order = binary.LittleEndian
			}
			return tiff, order, int64(order.Uint32(tiff[4:]))
		}
		rest = rest[end:]
	}
	return nil, nil, 0
}

// entry finds a tag in the directory at start. It returns the four bytes that hold the value, or where the value is.
func entry(tiff []byte, order binary.ByteOrder, start int64, tag uint16) []byte {
	if start+2 > int64(len(tiff)) {
		return nil
	}
	entries := tiff[start+2:]
	for n := order.Uint16(tiff[start:]); n > 0 && len(entries) >= 12; n-- {
		if order.Uint16(entries) == tag {
			return entries[8:12]
		}
		entries = entries[12:]
	}
	return nil
}

// turn makes a photo with the given EXIF flag upright. Phones use 3, 6 and 8, the others are mirrored.
func turn(src *image.RGBA, flag int) *image.RGBA {
	if flag == 1 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	size := image.Rect(0, 0, w, h)
	if flag >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	dst := image.NewRGBA(size)
	for y := range size.Dy() {
		for x := range size.Dx() {
			sx, sy := x, y
			if flag >= 5 {
				sx, sy = y, x
			}
			if flag == 2 || flag == 3 || flag == 7 || flag == 8 {
				sx = w - 1 - sx
			}
			if flag == 3 || flag == 4 || flag == 6 || flag == 7 {
				sy = h - 1 - sy
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}

func scale(src image.Image, side int) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if longest := max(w, h); longest > side {
		w, h = max(1, w*side/longest), max(1, h*side/longest)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src) // for transparent PNG
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

func encode(img image.Image, quality int) ([]byte, error) {
	var out bytes.Buffer
	err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality})
	return out.Bytes(), err
}
