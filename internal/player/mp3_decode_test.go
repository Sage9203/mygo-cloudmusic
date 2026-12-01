package player

import (
	"errors"
	"os"
	"testing"
)

type mp3PanicReader struct{}

func (mp3PanicReader) Read(buf []byte) (int, error) {
	return int(buf[len(buf)]), nil
}

// Opening or reading a decoder that panics must report an error instead.
func TestMP3DecoderRuntimePanicReturnsError(t *testing.T) {
	reader := mp3PanicReader{}
	if decoder, err := newMP3Decoder(reader); decoder != nil || err != errBadMP3Frame {
		t.Fatalf("open returned decoder %v and error %v", decoder, err)
	}
	if n, err := readMP3PCM(reader, make([]byte, 4)); n != 0 || err != errBadMP3Frame {
		t.Fatalf("read returned %d bytes and error %v", n, err)
	}
}

// The final partial MP3 read keeps both the samples and the interrupted download's error.
func TestMP3PartialReadPreservesFailure(t *testing.T) {
	data, err := os.ReadFile("testdata/seek.mp3")
	if err != nil {
		t.Fatal(err)
	}
	dl := downloaded(data)
	dl.err = errors.New("MP3 download interrupted")
	s, err := openMP3Stream(dl, 600000)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	buf := make([]float32, 1<<20)
	n, err := s.Read(buf)
	if n == 0 || n >= len(buf) || !errors.Is(err, dl.err) {
		t.Fatalf("partial read returned %d samples and %v, want samples and the interruption", n, err)
	}
}
