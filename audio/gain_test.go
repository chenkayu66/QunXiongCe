package audio

import (
	"encoding/binary"
	"testing"
)

func tinyPCM16WAV(samples []int16) []byte {
	dataSize := len(samples) * 2
	b := make([]byte, 44+dataSize)
	copy(b[0:4], "RIFF")
	binary.LittleEndian.PutUint32(b[4:8], uint32(36+dataSize))
	copy(b[8:12], "WAVE")
	copy(b[12:16], "fmt ")
	binary.LittleEndian.PutUint32(b[16:20], 16)
	binary.LittleEndian.PutUint16(b[20:22], 1)
	binary.LittleEndian.PutUint16(b[22:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], 48000)
	binary.LittleEndian.PutUint32(b[28:32], 96000)
	binary.LittleEndian.PutUint16(b[32:34], 2)
	binary.LittleEndian.PutUint16(b[34:36], 16)
	copy(b[36:40], "data")
	binary.LittleEndian.PutUint32(b[40:44], uint32(dataSize))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(b[44+i*2:46+i*2], uint16(s))
	}
	return b
}

func TestVolumePercentClamp(t *testing.T) {
	cases := map[float64]int{-1: 0, 0: 0, .5: 50, 1: 100, 2: 100}
	for in, want := range cases {
		if got := VolumePercent(in); got != want {
			t.Fatalf("VolumePercent(%v)=%d want %d", in, got, want)
		}
	}
}

func TestScalePCM16WAVLinearGain(t *testing.T) {
	src := tinyPCM16WAV([]int16{10000, -10000, 2000, -2000})
	out, ok := ScalePCM16WAV(src, .5)
	if !ok {
		t.Fatal("ScalePCM16WAV returned false")
	}
	want := []int16{5000, -5000, 1000, -1000}
	for i, w := range want {
		got := int16(binary.LittleEndian.Uint16(out[44+i*2 : 46+i*2]))
		if got != w {
			t.Fatalf("sample %d=%d want %d", i, got, w)
		}
	}
	if string(out[:44]) != string(src[:44]) {
		t.Fatal("WAV header changed")
	}
}

func TestScalePCM16WAVRejectsInvalid(t *testing.T) {
	if _, ok := ScalePCM16WAV([]byte("not wav"), .5); ok {
		t.Fatal("invalid data unexpectedly accepted")
	}
}
