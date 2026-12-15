package onyx

import "unicode/utf8"

const (
	vs15 = 0xFE0E
	vs16 = 0xFE0F
)

// graphemeProp returns the grapheme cluster break property of r.
func graphemeProp(r rune) uint8 {
	if r >= 0x20 && r <= 0x7e {
		return 0
	}
	lo, hi := 0, len(graphemeRanges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		rg := graphemeRanges[mid]
		switch {
		case r < rg.lo:
			hi = mid
		case r > rg.hi:
			lo = mid + 1
		default:
			return rg.prop
		}
	}
	return 0
}

func inRuneSpans(r rune, spans []runeSpan) bool {
	lo, hi := 0, len(spans)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		sp := spans[mid]
		switch {
		case r < sp.lo:
			hi = mid
		case r > sp.hi:
			lo = mid + 1
		default:
			return true
		}
	}
	return false
}

// runeWidth returns the cell width of a single rune.
func runeWidth(r rune) int {
	switch graphemeProp(r) {
	case propControl, propCR, propLF, propExtend, propZWJ:
		return 0
	case propRegionalIndicator:
		return 2
	case propExtendedPictographic:
		if inRuneSpans(r, emojiPresentationRanges) {
			return 2
		}
		return 1
	}
	switch r {
	case 0x2e3a:
		return 3
	case 0x2e3b:
		return 4
	}
	if inRuneSpans(r, wideRanges) {
		return 2
	}
	return 1
}

// nextGrapheme returns the byte length and cell width of the first grapheme
// cluster in s.
func nextGrapheme(s string) (size, width int) {
	if s == "" {
		return 0, 0
	}
	first, firstSize := utf8.DecodeRuneInString(s)
	firstProp := graphemeProp(first)
	prevProp := firstProp
	size = firstSize

	riCount := 0
	if firstProp == propRegionalIndicator {
		riCount = 1
	}
	// epState: 0 = no suffix, 1 = Extended_Pictographic Extend*,
	// 2 = Extended_Pictographic Extend* ZWJ.
	epState := 0
	if firstProp == propExtendedPictographic {
		epState = 1
	}

	for size < len(s) {
		r, n := utf8.DecodeRuneInString(s[size:])
		prop := graphemeProp(r)
		join := false
		switch {
		case prevProp == propCR && prop == propLF:
			join = true
		case prevProp == propCR || prevProp == propLF || prevProp == propControl:
			join = false
		case prop == propCR || prop == propLF || prop == propControl:
			join = false
		case prevProp == propL && (prop == propL || prop == propV || prop == propLV || prop == propLVT):
			join = true
		case (prevProp == propLV || prevProp == propV) && (prop == propV || prop == propT):
			join = true
		case (prevProp == propLVT || prevProp == propT) && prop == propT:
			join = true
		case prop == propExtend || prop == propZWJ:
			join = true
		case prop == propSpacingMark:
			join = true
		case prevProp == propPrepend:
			join = true
		case epState == 2 && prop == propExtendedPictographic:
			join = true
		case prevProp == propRegionalIndicator && prop == propRegionalIndicator && riCount%2 == 1:
			join = true
		}
		if !join {
			break
		}
		if prop == propRegionalIndicator {
			riCount++
		}
		switch prop {
		case propExtendedPictographic:
			epState = 1
		case propExtend:
			if epState == 2 {
				epState = 0
			}
		case propZWJ:
			if epState == 1 {
				epState = 2
			} else {
				epState = 0
			}
		default:
			epState = 0
		}
		prevProp = prop
		size += n
	}
	return size, clusterWidth(s[:size], firstSize, first, firstProp)
}

func clusterWidth(cluster string, firstSize int, first rune, firstProp uint8) int {
	width := runeWidth(first)
	rest := cluster[firstSize:]
	if firstProp == propExtendedPictographic {
		for _, r := range rest {
			switch r {
			case vs15:
				width = 1
			case vs16:
				width = 2
			}
		}
		return width
	}
	if firstProp == propRegionalIndicator || firstProp == propL {
		return width
	}
	for _, r := range rest {
		width += runeWidth(r)
	}
	return width
}
