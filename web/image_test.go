package web

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"
)

func TestShrink(t *testing.T) {
	var plain, wide, small, gifFile, huge bytes.Buffer
	png.Encode(&huge, image.NewGray(image.Rect(0, 0, 8000, 8000))) // valid, and over 60 megapixels
	jpeg.Encode(&plain, image.NewGray(image.Rect(0, 0, 3000, 1500)), nil)
	png.Encode(&wide, image.NewGray(image.Rect(0, 0, 9000, 1)))
	png.Encode(&small, image.NewGray(image.Rect(0, 0, 50, 40)))
	gif.Encode(&gifFile, image.NewGray(image.Rect(0, 0, 50, 40)), nil)

	// The same photo with an EXIF segment right after the JPEG start marker.
	exif := []byte("Exif\x00\x00SECRET-GPS")
	tagged := append([]byte{0xff, 0xd8, 0xff, 0xe1}, binary.BigEndian.AppendUint16(nil, uint16(len(exif)+2))...)
	tagged = append(append(tagged, exif...), plain.Bytes()[2:]...)

	// A tiny PNG with a valid header that claims 60000 x 60000 pixels.
	bomb := bytes.Clone(small.Bytes())
	binary.BigEndian.PutUint32(bomb[16:], 60000)
	binary.BigEndian.PutUint32(bomb[20:], 60000)
	binary.BigEndian.PutUint32(bomb[29:], crc32.ChecksumIEEE(bomb[12:29]))
	if size, err := png.DecodeConfig(bytes.NewReader(bomb)); err != nil || size.Width != 60000 {
		t.Fatal("the test image is wrong", err)
	}

	for _, c := range []struct {
		name   string
		upload []byte
		w, h   int // 0 = must be refused
	}{
		{"large photo", plain.Bytes(), 1400, 700},
		{"with metadata", tagged, 1400, 700},
		{"extreme shape", wide.Bytes(), 1400, 1},
		{"small is not enlarged", small.Bytes(), 50, 40},
		{"cut off", plain.Bytes()[:plain.Len()/2], 0, 0},
		{"claims to be enormous", bomb, 0, 0},
		{"valid but too large", huge.Bytes(), 0, 0},
		{"other format", gifFile.Bytes(), 0, 0},
		{"html", []byte("<html><script>alert(1)</script>"), 0, 0},
		{"empty", nil, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			photo, thumb, err := shrink(c.upload)
			if c.w == 0 {
				if !errors.Is(err, errNotPhoto) {
					t.Fatalf("want errNotPhoto, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := jpeg.DecodeConfig(bytes.NewReader(photo))
			if err != nil || got.Width != c.w || got.Height != c.h {
				t.Fatalf("photo is %dx%d (%v), want %dx%d", got.Width, got.Height, err, c.w, c.h)
			}
			if got, err := jpeg.DecodeConfig(bytes.NewReader(thumb)); err != nil || max(got.Width, got.Height) > thumbSide {
				t.Fatalf("thumb is %dx%d (%v)", got.Width, got.Height, err)
			}
			if bytes.Contains(photo, []byte("SECRET")) || bytes.Contains(thumb, []byte("SECRET")) {
				t.Fatal("metadata survived")
			}
		})
	}
}

// A photo with a rotation flag must be stored upright. A broken flag must neither turn nor refuse the photo.
func TestShrinkRotation(t *testing.T) {
	// Lying photo, 80x40: white, with the top left quarter black.
	src := image.NewGray(image.Rect(0, 0, 80, 40))
	for i := range src.Pix {
		if i%80 >= 40 || i/80 >= 20 {
			src.Pix[i] = 255
		}
	}
	var plain bytes.Buffer
	jpeg.Encode(&plain, src, &jpeg.Options{Quality: 95})

	exif := func(order binary.AppendByteOrder, mark string, start uint32, flag uint16) []byte {
		b := order.AppendUint32(order.AppendUint16([]byte("Exif\x00\x00"+mark), 42), start)
		b = order.AppendUint16(b, 1) // one entry
		b = order.AppendUint32(order.AppendUint16(order.AppendUint16(b, 0x0112), 3), 1)
		return order.AppendUint16(order.AppendUint16(b, flag), 0)
	}
	big := func(flag uint16) []byte { return exif(binary.BigEndian, "MM", 8, flag) }
	corners := []string{"top left", "top right", "bottom left", "bottom right"}

	for _, c := range []struct {
		name  string
		exif  []byte
		tall  bool
		black string
	}{
		{"1", big(1), false, "top left"},
		{"2", big(2), false, "top right"},
		{"3", big(3), false, "bottom right"},
		{"4", big(4), false, "bottom left"},
		{"5", big(5), true, "top left"},
		{"6", big(6), true, "top right"},
		{"7", big(7), true, "bottom right"},
		{"8", big(8), true, "bottom left"},
		{"6 little endian", exif(binary.LittleEndian, "II", 8, 6), true, "top right"},
		{"unknown flag", big(9), false, "top left"},
		{"points outside", exif(binary.BigEndian, "MM", 0xffffffff, 6), false, "top left"},
		{"cut off entry", big(6)[:20], false, "top left"},
		{"cut off header", big(6)[:9], false, "top left"},
	} {
		t.Run(c.name, func(t *testing.T) {
			upload := binary.BigEndian.AppendUint16([]byte{0xff, 0xd8, 0xff, 0xe1}, uint16(len(c.exif)+2))
			upload = append(append(upload, c.exif...), plain.Bytes()[2:]...)
			photo, _, err := shrink(upload)
			if err != nil {
				t.Fatal(err)
			}
			got, err := jpeg.Decode(bytes.NewReader(photo))
			if err != nil {
				t.Fatal(err)
			}
			w, h := got.Bounds().Dx(), got.Bounds().Dy()
			if (h > w) != c.tall {
				t.Errorf("photo is %dx%d", w, h)
			}
			for i, corner := range corners {
				r, _, _, _ := got.At(w/4+i%2*w/2, h/4+i/2*h/2).RGBA()
				if (r < 0x8000) != (corner == c.black) {
					t.Errorf("%s: black is %v", corner, r < 0x8000)
				}
			}
		})
	}
}

// withDate puts metadata from a camera in front of a JPEG: a directory that points at a second one, with when it was taken.
func withDate(order binary.AppendByteOrder, mark, taken string, photo []byte) []byte {
	entry := func(b []byte, tag, kind uint16, count, value uint32) []byte {
		b = order.AppendUint32(order.AppendUint16(order.AppendUint16(b, tag), kind), count)
		return order.AppendUint32(b, value)
	}
	b := order.AppendUint32(order.AppendUint16([]byte("Exif\x00\x00"+mark), 42), 8)
	b = entry(order.AppendUint16(b, 1), 0x8769, 4, 1, 26) // 8 + 2 + 12 + 4
	b = entry(order.AppendUint16(order.AppendUint32(b, 0), 1), 0x9003, 2, 20, 44)
	b = append(order.AppendUint32(b, 0), taken...)
	out := binary.BigEndian.AppendUint16([]byte{0xff, 0xd8, 0xff, 0xe1}, uint16(len(b)+2))
	return append(append(out, b...), photo[2:]...)
}

func TestTaken(t *testing.T) {
	want := time.Date(2026, 12, 5, 19, 30, 1, 0, time.Local)
	good := withDate(binary.LittleEndian, "II", "2026:12:05 19:30:01\x00", picture(4, 4))
	outside := bytes.Clone(good)
	binary.LittleEndian.PutUint32(outside[12+18:], 0xffffffff) // where the second directory is
	for _, c := range []struct {
		name   string
		upload []byte
		want   time.Time
	}{
		{"little endian", good, want},
		{"big endian", withDate(binary.BigEndian, "MM", "2026:12:05 19:30:01\x00", picture(4, 4)), want},
		{"camera without a clock", withDate(binary.LittleEndian, "II", "0000:00:00 00:00:00\x00", picture(4, 4)), time.Time{}},
		{"text", withDate(binary.LittleEndian, "II", "<script>alert(1)</sc", picture(4, 4)), time.Time{}},
		{"cut off date", withDate(binary.LittleEndian, "II", "2026:12", picture(4, 4)), time.Time{}},
		{"points outside", outside, time.Time{}},
		{"no metadata", picture(4, 4), time.Time{}},
		{"not a JPEG", []byte("II"), time.Time{}},
		{"empty", nil, time.Time{}},
	} {
		if got := taken(c.upload); !got.Equal(c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
