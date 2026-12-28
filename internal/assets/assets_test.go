package assets

import (
	"bytes"
	"testing"
)

func TestEmbeddedIcons(t *testing.T) {
	if !bytes.HasPrefix(IconPNG(), []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Fatal("IconPNG does not contain PNG data")
	}
	if !bytes.HasPrefix(IconICO(), []byte{0x00, 0x00, 0x01, 0x00}) {
		t.Fatal("IconICO does not contain ICO data")
	}
}
