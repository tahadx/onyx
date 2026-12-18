package terminal

import (
	"encoding/base64"
	"hash/fnv"
	"strconv"
)

type imagePlace struct {
	x, y, w, h int
	png        []byte
}

// PlaceImage queues a PNG to be drawn over the cell rectangle on the next Show.
// Terminals that speak the Kitty graphics protocol display it. Others ignore
// the sequence. The same PNG bytes are transmitted once and placed again on
// later frames.
func (s *Screen) PlaceImage(x, y, w, h int, png []byte) {
	if len(png) == 0 || w <= 0 || h <= 0 {
		return
	}
	s.images = append(s.images, imagePlace{x: x, y: y, w: w, h: h, png: png})
}

func (s *Screen) appendImages(dst []byte) []byte {
	if len(s.images) == 0 && len(s.sent) == 0 {
		return dst
	}
	if s.sent == nil {
		s.sent = map[uint32]struct{}{}
	}
	seen := make(map[uint32]struct{}, len(s.images))
	for _, p := range s.images {
		id := placementImageID(p)
		seen[id] = struct{}{}
		if _, ok := s.sent[id]; !ok {
			dst = appendKittyTransmit(dst, id, p.png)
			s.sent[id] = struct{}{}
		}
		dst = appendCursorAt(dst, p.x, p.y)
		dst = appendKittyPlace(dst, id, p.w, p.h)
	}
	s.images = s.images[:0]
	dst = s.deleteMissing(dst, seen)
	s.curX, s.curY = -1, -1
	s.styleSet = false
	return dst
}

func (s *Screen) deleteImages(dst []byte) []byte {
	for id := range s.sent {
		dst = appendKittyDelete(dst, id)
	}
	s.sent = nil
	return dst
}

func (s *Screen) deleteMissing(dst []byte, seen map[uint32]struct{}) []byte {
	for id := range s.sent {
		if _, ok := seen[id]; ok {
			continue
		}
		dst = appendKittyDelete(dst, id)
		delete(s.sent, id)
	}
	return dst
}

func pngID(png []byte) uint32 {
	h := fnv.New32a()
	_, _ = h.Write(png)
	id := h.Sum32()
	if id == 0 {
		return 1
	}
	return id
}

// placementImageID gives each placement of a picture its own image id (the
// same PNG placed at several cells would otherwise share one placement and
// overwrite itself). The id stays stable while the placement does not move,
// so repeated frames reuse the transmitted image; when a placement disappears
// the existing deleteMissing path frees it.
func placementImageID(p imagePlace) uint32 {
	h := fnv.New32a()
	_, _ = h.Write(p.png)
	var meta [16]byte
	put := func(off, v int) {
		meta[off] = byte(v >> 24)
		meta[off+1] = byte(v >> 16)
		meta[off+2] = byte(v >> 8)
		meta[off+3] = byte(v)
	}
	put(0, p.x)
	put(4, p.y)
	put(8, p.w)
	put(12, p.h)
	_, _ = h.Write(meta[:])
	id := h.Sum32()
	if id == 0 {
		return 1
	}
	return id
}

func appendCursorAt(dst []byte, x, y int) []byte {
	dst = append(dst, '\x1b', '[')
	dst = strconv.AppendInt(dst, int64(y+1), 10)
	dst = append(dst, ';')
	dst = strconv.AppendInt(dst, int64(x+1), 10)
	dst = append(dst, 'H')
	return dst
}

func appendKittyTransmit(dst []byte, id uint32, png []byte) []byte {
	payload := base64.StdEncoding.EncodeToString(png)
	const chunk = 4096
	if payload == "" {
		return dst
	}
	for start := 0; start < len(payload); start += chunk {
		end := min(start+chunk, len(payload))
		more := "0"
		if end < len(payload) {
			more = "1"
		}
		var params []byte
		if start == 0 {
			params = append(params, "a=t,f=100,q=2,i="...)
			params = strconv.AppendUint(params, uint64(id), 10)
			params = append(params, ",m="...)
			params = append(params, more...)
		} else {
			params = append(params, "q=2,m="...)
			params = append(params, more...)
		}
		dst = appendKitty(dst, params, payload[start:end])
		if end == len(payload) {
			break
		}
	}
	return dst
}

func appendKittyPlace(dst []byte, id uint32, w, h int) []byte {
	params := append([]byte{}, "a=p,q=2,z=1,i="...)
	params = strconv.AppendUint(params, uint64(id), 10)
	params = append(params, ",c="...)
	params = strconv.AppendInt(params, int64(w), 10)
	params = append(params, ",r="...)
	params = strconv.AppendInt(params, int64(h), 10)
	return appendKitty(dst, params, "")
}

func appendKittyDelete(dst []byte, id uint32) []byte {
	params := append([]byte{}, "a=d,d=i,q=2,i="...)
	params = strconv.AppendUint(params, uint64(id), 10)
	return appendKitty(dst, params, "")
}

func appendKitty(dst, params []byte, payload string) []byte {
	dst = append(dst, "\x1b_G"...)
	dst = append(dst, params...)
	dst = append(dst, ';')
	dst = append(dst, payload...)
	dst = append(dst, "\x1b\\"...)
	return dst
}
