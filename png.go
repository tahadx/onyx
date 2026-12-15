package onyx

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"math"
)

// encodePNG encodes a packed RGBA image as a PNG. rgba must hold
// width*height*4 bytes. A non-positive size or a short buffer returns nil.
func encodePNG(width, height int, rgba []byte) []byte {
	if width <= 0 || height <= 0 || width > 4096 || height > 4096 || len(rgba) < width*height*4 {
		return nil
	}
	var raw bytes.Buffer
	stride := width * 4
	for y := range height {
		raw.WriteByte(0)
		raw.Write(rgba[y*stride : (y+1)*stride])
	}
	var zbuf bytes.Buffer
	zw := zlib.NewWriter(&zbuf)
	_, _ = zw.Write(raw.Bytes())
	_ = zw.Close()

	var out bytes.Buffer
	out.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	writePNGChunk(&out, "IHDR", pngIHDR(width, height))
	writePNGChunk(&out, "IDAT", zbuf.Bytes())
	writePNGChunk(&out, "IEND", nil)
	return out.Bytes()
}

func pngIHDR(width, height int) []byte {
	hdr := make([]byte, 13)
	binary.BigEndian.PutUint32(hdr[0:], uint32Checked(width))
	binary.BigEndian.PutUint32(hdr[4:], uint32Checked(height))
	hdr[8] = 8  // bit depth
	hdr[9] = 6  // RGBA
	hdr[10] = 0 // compression
	hdr[11] = 0 // filter
	hdr[12] = 0 // interlace
	return hdr
}

func writePNGChunk(out *bytes.Buffer, kind string, data []byte) {
	var lenb [4]byte
	binary.BigEndian.PutUint32(lenb[:], uint32Checked(len(data)))
	out.Write(lenb[:])
	out.WriteString(kind)
	out.Write(data)
	sum := crc32.NewIEEE()
	_, _ = sum.Write([]byte(kind))
	_, _ = sum.Write(data)
	var crc [4]byte
	binary.BigEndian.PutUint32(crc[:], sum.Sum32())
	out.Write(crc[:])
}

// uint32Checked converts a non-negative length that fits in uint32.
// Callers reject wider images before encoding.
func uint32Checked(n int) uint32 {
	if n < 0 || uint64(n) > math.MaxUint32 {
		return 0
	}
	return uint32(n)
}
