package covers

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"os/exec"
	"testing"
)

func TestNormalizeSceneSourceConvertsAVIF(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	raw, err := os.ReadFile("testdata/tiny.avif")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(raw)); err == nil {
		t.Fatal("fixture must be undecodable by the Go standard decoders")
	}
	out, err := NormalizeSceneSource(context.Background(), raw)
	if err != nil {
		t.Fatalf("AVIF source rejected: %v", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || format != "png" || cfg.Width != 48 || cfg.Height != 72 {
		t.Fatalf("converted source = %v %v %+v", format, err, cfg)
	}
}

func TestNormalizeSceneSourceLeavesDecodableImagesAlone(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 6))); err != nil {
		t.Fatal(err)
	}
	out, err := NormalizeSceneSource(context.Background(), buf.Bytes())
	if err != nil || !bytes.Equal(out, buf.Bytes()) {
		t.Fatalf("decodable image must pass through untouched, err=%v", err)
	}
}

func TestNormalizeSceneSourceRejectsGarbage(t *testing.T) {
	if _, err := NormalizeSceneSource(context.Background(), []byte("not an image")); err == nil {
		t.Fatal("garbage must still be rejected")
	}
}
