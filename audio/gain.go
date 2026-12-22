package audio

import (
	"encoding/binary"
	"math"
)

func VolumePercent(v float64) int {
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	return int(math.Round(v * 100))
}

// UI78 halves the existing animation channel once, after the user's master
// setting. Persisted volume and original WAV files are left intact.
func AnimationVolumePercent78(v float64) int {
	return int(math.Round(float64(VolumePercent(v)) * .5))
}

// AR1: another 50% above TDN1's 130%, hence 195% of the master level.
// This leaves the master setting, impact cue and all other animations intact.
func CriticalVideoVolumePercentCDE1(v float64) int {
	return int(math.Round(float64(VolumePercent(v)) * 1.95))
}

// ScalePCM16WAV keeps the RIFF/WAVE container byte-for-byte except for signed
// 16-bit PCM samples inside the data chunk. This is the reusable master-gain
// primitive for current and future Overlay sound effects.
func ScalePCM16WAV(src []byte, gain float64) ([]byte, bool) {
	if len(src) < 12 || string(src[0:4]) != "RIFF" || string(src[8:12]) != "WAVE" {
		return nil, false
	}
	if gain < 0 {
		gain = 0
	} else if gain > 1 {
		gain = 1
	}

	formatPCM := false
	bits16 := false
	dataStart, dataEnd := -1, -1
	for off := 12; off+8 <= len(src); {
		chunkSize := int(binary.LittleEndian.Uint32(src[off+4 : off+8]))
		start := off + 8
		end := start + chunkSize
		if chunkSize < 0 || end < start || end > len(src) {
			return nil, false
		}
		switch string(src[off : off+4]) {
		case "fmt ":
			if chunkSize < 16 {
				return nil, false
			}
			formatPCM = binary.LittleEndian.Uint16(src[start:start+2]) == 1
			bits16 = binary.LittleEndian.Uint16(src[start+14:start+16]) == 16
		case "data":
			dataStart, dataEnd = start, end
		}
		off = end
		if chunkSize&1 != 0 {
			off++
		}
	}
	if !formatPCM || !bits16 || dataStart < 0 || dataEnd <= dataStart || (dataEnd-dataStart)%2 != 0 {
		return nil, false
	}

	out := append([]byte(nil), src...)
	for i := dataStart; i+1 < dataEnd; i += 2 {
		s := int16(binary.LittleEndian.Uint16(src[i : i+2]))
		v := int(math.Round(float64(s) * gain))
		if v > 32767 {
			v = 32767
		} else if v < -32768 {
			v = -32768
		}
		binary.LittleEndian.PutUint16(out[i:i+2], uint16(int16(v)))
	}
	return out, true
}
