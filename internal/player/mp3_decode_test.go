package player

import "testing"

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
