package player

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"
)

const (
	seekFixtureRate  = 44100
	seekFixtureBlock = 4096
	seekFixtureLast  = 512 * seekFixtureBlock
)

func longSeekFLAC(t *testing.T) ([]byte, []meta.SeekPoint) {
	t.Helper()
	var buf bytes.Buffer
	enc, err := flac.NewEncoder(&buf, &meta.StreamInfo{
		BlockSizeMin: seekFixtureBlock, BlockSizeMax: seekFixtureBlock,
		SampleRate: seekFixtureRate, NChannels: 2, BitsPerSample: 16, NSamples: seekFixtureLast + 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	start := buf.Len()
	var points []meta.SeekPoint
	for at := 0; at <= seekFixtureLast; at += seekFixtureBlock {
		n := min(seekFixtureBlock, seekFixtureLast+1-at)
		if at == 384*seekFixtureBlock || at >= seekFixtureLast-3*seekFixtureBlock {
			points = append(points, meta.SeekPoint{SampleNum: uint64(at), Offset: uint64(buf.Len() - start), NSamples: uint16(n)})
		}
		f := &frame.Frame{Header: frame.Header{HasFixedBlockSize: true, BlockSize: uint16(n), SampleRate: seekFixtureRate, Channels: frame.ChannelsLR, BitsPerSample: 16}}
		for ch := range 2 {
			pcm := make([]int32, n)
			for i := range pcm {
				if at >= seekFixtureLast/2 {
					pcm[i] = int32((at+i)*(97+ch*20)%32000 - 16000)
				}
			}
			f.Subframes = append(f.Subframes, &frame.Subframe{SubHeader: frame.SubHeader{Pred: frame.PredVerbatim}, Samples: pcm, NSamples: n})
		}
		if err := enc.WriteFrame(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), points
}

func withFLACSeekTable(t *testing.T, data []byte, points []meta.SeekPoint, extra []byte) []byte {
	t.Helper()
	metadata, err := scanFLACMetadata(downloaded(data), 0)
	if err != nil {
		t.Fatal(err)
	}
	start := metadata.start
	table, err := binary.Append(nil, binary.BigEndian, points)
	if err != nil {
		t.Fatal(err)
	}
	table = append(table, extra...)
	out := append([]byte(nil), data[:start]...)
	out[4] &^= 0x80 // STREAMINFO is followed by the new last metadata block.
	n := len(table)
	out = append(out, 0x83, byte(n>>16), byte(n>>8), byte(n))
	out = append(out, table...)
	return append(out, data[start:]...)
}

type countedFLACFile struct {
	*os.File
	offsets []int64
}

func (f *countedFLACFile) ReadAt(b []byte, at int64) (int, error) {
	f.offsets = append(f.offsets, at)
	return f.File.ReadAt(b, at)
}

func seekFLAC(t *testing.T, data []byte, target int64, want []float32) (probes, reads int, began int64) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "seek.flac")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	reader := &countedFLACFile{File: file}
	d := opened(file, int64(len(data)))
	d.file = reader
	s, err := openStream(d, 0)
	if err != nil {
		d.Close()
		t.Fatal(err)
	}
	defer s.Close()
	reader.offsets = nil
	if err := s.SetPosition(target); err != nil {
		t.Fatal(err)
	}
	probes = len(reader.offsets)
	got := readSignal(t, s, 4096)
	if !slices.Equal(got, want) {
		t.Fatalf("seek %d: got %d PCM values, want %d matching sequential decode", target, len(got), len(want))
	}
	return probes, len(reader.offsets) - probes, reader.offsets[probes]
}

// An indexed jump to a short final block should skip the full-file search and decode.
func TestFLACSeekTable(t *testing.T) {
	data, points := longSeekFLAC(t)
	reference := decodeAll(t, data)
	if len(reference) != 2*(seekFixtureLast+1) {
		t.Fatalf("decoded %d PCM values", len(reference))
	}
	indexed := withFLACSeekTable(t, data, points, nil)
	for _, tc := range []struct {
		name    string
		target  int64
		point   meta.SeekPoint
		nearEnd bool
	}{
		{"exact", seekFixtureLast, points[4], true},
		{"between", 384*seekFixtureBlock + 100, points[0], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := reference[tc.target*2:]
			legacyProbes, legacyReads, legacyStart := seekFLAC(t, data, tc.target, want)
			probes, reads, start := seekFLAC(t, indexed, tc.target, want)
			t.Logf("file ReadAt calls (seek probes / tail decode): no table %d/%d, indexed %d/%d", legacyProbes, legacyReads, probes, reads)
			const metadataEnd = 42
			wantStart := int64(metadataEnd+4+18*len(points)) + int64(tc.point.Offset)
			if start != wantStart || (tc.nearEnd && (legacyStart != metadataEnd || reads >= legacyReads)) || (!tc.nearEnd && probes >= legacyProbes) {
				t.Fatalf("start offset: legacy=%d, indexed=%d, want indexed=%d; need fewer probe and tail reads", legacyStart, start, wantStart)
			}
		})
	}

	// Bad metadata and a valid byte offset that points to the wrong frame both
	// leave the old search and exact tail samples available.
	for _, tc := range []struct {
		name   string
		points []meta.SeekPoint
		extra  []byte
	}{
		{"malformed-length", points, []byte{0}},
		{"unsorted", []meta.SeekPoint{points[4], points[3]}, nil},
		{"wrong-frame", []meta.SeekPoint{{SampleNum: seekFixtureLast, Offset: points[3].Offset, NSamples: 1}}, nil},
		{"outside-file", []meta.SeekPoint{{SampleNum: seekFixtureLast, Offset: ^uint64(0), NSamples: 1}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := withFLACSeekTable(t, data, tc.points, tc.extra)
			_, _, start := seekFLAC(t, file, seekFixtureLast, reference[seekFixtureLast*2:])
			if wantStart := int64(42 + 4 + 18*len(tc.points) + len(tc.extra)); start != wantStart {
				t.Fatalf("first decode read at %d, want legacy start %d", start, wantStart)
			}
		})
	}
	t.Run("between-distant-points", func(t *testing.T) {
		target := int64(430*seekFixtureBlock + 77)
		want := reference[target*2:]
		seekFLAC(t, indexed, target, want)
		badUpper := points[1]
		badUpper.Offset = points[2].Offset
		bad := withFLACSeekTable(t, data, []meta.SeekPoint{points[0], badUpper}, nil)
		_, _, legacy := seekFLAC(t, data, target, want)
		_, _, rejected := seekFLAC(t, bad, target, want)
		if rejected != legacy+4+2*18 {
			t.Fatalf("untrusted upper point changed the decode start: %d vs %d", rejected, legacy)
		}
	})

}
