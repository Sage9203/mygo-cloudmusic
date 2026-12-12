package player

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"slices"
	"sync"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"
)

// flacStream decodes a FLAC download for package audio: the lossless and
// Hi-Res streams. Its frames stand alone, borrowing nothing from those
// before, so a seek lands on the very sample: decoding from the frame that
// holds it, found by its header near where the bytes say it is.
type flacStream struct {
	dl         *download
	info       *meta.StreamInfo
	start      int64 // the first frame's byte, after the metadata
	r          *bufio.Reader
	pos        int64     // the frame Read returns next
	skip       int64     // frames to drop before it, after a seek
	pend       []float32 // decoded, and not yet read: stereo
	buf        []float32 // owns output storage while pend advances through it
	spec       *spectrum
	drop       func() // lets the download go, as the stream closes
	once       sync.Once
	seekPoints []meta.SeekPoint
}

func openFLACStream(dl *download) (*flacStream, error) {
	from := id3Size(dl)
	metadata, err := scanFLACMetadata(dl, from)
	if err != nil {
		return nil, err
	}
	start := metadata.start
	data := dl.peek(from, int(start-from))
	st, err := flac.New(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	s := &flacStream{dl: dl, info: st.Info, start: start, drop: dl.Close}
	if s.info.NChannels == 0 || s.info.SampleRate == 0 {
		return nil, errors.New("flac: no stream info")
	}
	if metadata.seekSize != 0 {
		off := metadata.seekOffset - from
		s.seekPoints = parseFLACSeekTable(data[off:off+metadata.seekSize], s.info.NSamples)
	}
	s.spec = newSpectrum(int(s.info.SampleRate), int64(s.info.NSamples))
	s.r = bufio.NewReaderSize(&downloadReader{d: dl, pos: start}, 64<<10)
	return s, nil
}

type flacMetadata struct {
	start, seekOffset, seekSize int64
}

// scanFLACMetadata locates the first audio frame and the optional seek table.
func scanFLACMetadata(dl *download, off int64) (flacMetadata, error) {
	var metadata flacMetadata
	if dl.waitFor(off+4) < off+4 || string(dl.peek(off, 4)) != "fLaC" {
		return metadata, errors.New("flac: not a FLAC file")
	}
	off += 4
	for {
		if dl.waitFor(off+4) < off+4 {
			return metadata, io.ErrUnexpectedEOF
		}
		h := dl.peek(off, 4)
		size := int64(h[1])<<16 | int64(h[2])<<8 | int64(h[3])
		off += 4
		if h[0]&0x7f == byte(meta.TypeSeekTable) {
			if metadata.seekOffset == 0 {
				metadata.seekOffset, metadata.seekSize = off, size
			} else {
				metadata.seekSize = 0 // a stream may contain only one seek table
			}
		}
		off += size
		if h[0]&0x80 != 0 {
			if dl.waitFor(off) < off {
				return metadata, io.ErrUnexpectedEOF
			}
			metadata.start = off
			return metadata, nil
		}
	}
}

// parseFLACSeekTable ignores a malformed table so audio remains playable.
func parseFLACSeekTable(data []byte, total uint64) []meta.SeekPoint {
	const pointSize = 18
	if len(data)%pointSize != 0 {
		return nil
	}
	var points []meta.SeekPoint
	placeholder := false
	for len(data) != 0 {
		p := meta.SeekPoint{
			SampleNum: binary.BigEndian.Uint64(data),
			Offset:    binary.BigEndian.Uint64(data[8:]),
			NSamples:  binary.BigEndian.Uint16(data[16:]),
		}
		data = data[pointSize:]
		if p.SampleNum == meta.PlaceholderPoint {
			placeholder = true
			continue
		}
		// Sample positions are at most 36 bits in STREAMINFO.
		if placeholder || p.SampleNum >= 1<<36 || p.NSamples == 0 ||
			(total != 0 && p.SampleNum+uint64(p.NSamples) > total) {
			return nil
		}
		if len(points) != 0 {
			prev := points[len(points)-1]
			if p.SampleNum < prev.SampleNum+uint64(prev.NSamples) || p.Offset <= prev.Offset {
				return nil
			}
		}
		points = append(points, p)
	}
	return points
}

func (s *flacStream) SampleRate() int { return int(s.info.SampleRate) }
func (s *flacStream) Channels() int   { return 2 }

func (s *flacStream) Len() int64 {
	if s.info.NSamples == 0 {
		return -1
	}
	return int64(s.info.NSamples)
}

// parse parses the frame r is at: its header, then its samples, taking
// what the header leaves to the stream info from there.
func (s *flacStream) parse(r io.Reader) (*frame.Frame, error) {
	f, err := frame.New(r)
	if err != nil {
		return nil, err
	}
	if f.BitsPerSample == 0 {
		f.BitsPerSample = s.info.BitsPerSample
	}
	if f.SampleRate == 0 {
		f.SampleRate = s.info.SampleRate
	}
	if err := f.Parse(); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *flacStream) Read(dst []float32) (int, error) {
	for len(s.pend) == 0 {
		f, err := s.parse(s.r)
		if err != nil {
			if err == io.EOF && s.info.NSamples > 0 && s.pos < int64(s.info.NSamples) {
				err = io.ErrUnexpectedEOF
			}
			if err == io.ErrUnexpectedEOF && s.info.NSamples > 0 && s.pos >= int64(s.info.NSamples) {
				err = io.EOF
			}
			return 0, err
		}
		s.decode(f)
	}
	n := copy(dst[:len(dst)/2*2], s.pend)
	s.pend = s.pend[n:]
	s.spec.feed(s.pos, dst[:n])
	s.pos += int64(n / 2)
	return n, nil
}

// decode adds a frame's samples to those pending, in stereo, but those to
// skip.
func (s *flacStream) decode(f *frame.Frame) {
	n := int64(f.BlockSize)
	from := min(s.skip, n)
	s.skip -= from
	if from == n {
		return
	}
	left, right := f.Subframes[0].Samples, f.Subframes[0].Samples
	if len(f.Subframes) > 1 {
		right = f.Subframes[1].Samples
	}
	scale := float32(1 / math.Exp2(float64(f.BitsPerSample-1)))
	if cap(s.buf) < int(n)*2 {
		s.buf = make([]float32, 0, n*2)
	}
	out := s.buf[:0]
	for i := from; i < n; i++ {
		out = append(out, float32(left[i])*scale, float32(right[i])*scale)
	}
	s.buf, s.pend = out, out
}

// SetPosition goes to frame: to the frame of FLAC holding it, then drops
// what comes before it there. It finds that frame by the secant method,
// guessing where in the bytes it is from the frames found on either side,
// until one is found less than a second before it.
func (s *flacStream) SetPosition(target int64) error {
	total := int64(s.info.NSamples)
	size := s.dl.size
	if size <= 0 {
		size = s.dl.waitFor(math.MaxInt64)
	}
	loOff, lo := s.start, int64(0)
	hiOff, hi := size, total
	if left, right, ok := s.indexedBounds(target, size); ok {
		loOff, lo = s.start+int64(left.Offset), int64(left.SampleNum)
		if right.NSamples != 0 {
			hiOff, hi = s.start+int64(right.Offset), int64(right.SampleNum)
		}
	}
	for tries := 0; tries < 8 && target-lo > int64(s.info.SampleRate) && hi > lo; tries++ {
		guess := loOff + int64(float64(hiOff-loOff)*float64(target-lo)/float64(hi-lo))
		off, at, ok := s.frameAfter(max(guess, loOff+1), hiOff)
		if !ok {
			break
		}
		if at > target {
			hiOff, hi = off, at
		} else {
			loOff, lo = off, at
		}
	}
	s.r = bufio.NewReaderSize(&downloadReader{d: s.dl, pos: loOff}, 64<<10)
	s.pos, s.skip, s.pend = target, target-lo, s.pend[:0]
	return nil
}

// indexedBounds verifies only the seek points used to narrow this jump.
func (s *flacStream) indexedBounds(target, size int64) (left, right meta.SeekPoint, ok bool) {
	if len(s.seekPoints) == 0 || target < 0 || size <= s.start {
		return
	}
	i, exact := slices.BinarySearchFunc(s.seekPoints, uint64(target), func(p meta.SeekPoint, target uint64) int {
		return cmp.Compare(p.SampleNum, target)
	})
	if !exact {
		i--
	}
	if i < 0 {
		return
	}
	s.dl.mu.Lock()
	available := min(size, s.dl.n)
	s.dl.mu.Unlock()
	left = s.seekPoints[i]
	if !s.verifySeekPoint(left, available) {
		return
	}
	if target-int64(left.SampleNum) > int64(s.info.SampleRate) && i+1 < len(s.seekPoints) {
		right = s.seekPoints[i+1]
		if !s.verifySeekPoint(right, available) {
			return
		}
	}
	return left, right, true
}

// verifySeekPoint checks the frame itself without waiting for undownloaded bytes.
func (s *flacStream) verifySeekPoint(p meta.SeekPoint, available int64) bool {
	if available <= s.start || p.Offset >= uint64(available-s.start) {
		return false
	}
	off := s.start + int64(p.Offset)
	reader := &downloadReader{d: s.dl, pos: off}
	at, count, ok := s.frameAt(bufio.NewReaderSize(io.LimitReader(reader, available-off), 16<<10))
	return ok && at == int64(p.SampleNum) && count == p.NSamples
}

// frameAfter returns where the first whole frame at or after off and
// before end starts, and the frame of sound it starts with. Bytes that
// only look like a frame's header within the audio fail its checksums.
func (s *flacStream) frameAfter(off, end int64) (int64, int64, bool) {
	w := window{dl: s.dl}
	for ; off+2 < end; off++ {
		if s.dl.waitFor(off+2) < off+2 {
			return 0, 0, false
		}
		b := w.at(off, 2)
		if b[0] != 0xff || b[1]&0xfe != 0xf8 {
			continue
		}
		r := bufio.NewReaderSize(&downloadReader{d: s.dl, pos: off}, 16<<10)
		if at, _, ok := s.frameAt(r); ok {
			return off, at, true
		}
	}
	return 0, 0, false
}

// frameAt returns the frame of sound the frame of FLAC at off starts with,
// if a whole one is there. The decoder may panic on bytes that only
// passed the header's checksum.
func (s *flacStream) frameAt(r io.Reader) (at int64, count uint16, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	f, err := s.parse(r)
	if err != nil || f.Channels.Count() != int(s.info.NChannels) {
		return 0, 0, false
	}
	if f.HasFixedBlockSize {
		// The last block can be shorter than the fixed stride.
		return int64(f.Num) * int64(s.info.BlockSizeMax), f.BlockSize, true
	}
	return int64(f.Num), f.BlockSize, true // variable-block headers already count samples
}

func (s *flacStream) Close() error {
	s.once.Do(s.drop)
	return nil
}

func (s *flacStream) source() (*download, *spectrum) { return s.dl, s.spec }
