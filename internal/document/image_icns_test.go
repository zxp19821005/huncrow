package document

import (
	"encoding/binary"
	"strings"
	"testing"
)

// icnsFixture builds an ICNS file with the given chunk types. Chunk payloads
// are opaque here: dimensions come from chunk types, not from pixel data.
func icnsFixture(types ...string) string {
	body := []byte("icns")
	body = binary.BigEndian.AppendUint32(body, 0) // Length filled below.
	for _, typ := range types {
		chunk := make([]byte, 8)
		copy(chunk, typ)
		binary.BigEndian.PutUint32(chunk[4:8], 8)
		body = append(body, chunk...)
	}
	binary.BigEndian.PutUint32(body[4:8], uint32(len(body)))
	return string(body)
}

func TestICNSMetadata(t *testing.T) {
	for _, tt := range []imageFixture{
		{"single.icns", icnsFixture("ic08"), 256, 256},
		{"largest.icns", icnsFixture("icp4", "il32", "ic08", "ic09"), 512, 512},
		{"retina.icns", icnsFixture("ic07", "ic14"), 1024, 1024},
		{"legacy.icns", icnsFixture("is32", "ih32", "it32"), 512, 512},
		{"unknown-types.icns", icnsFixture("icnV", "abcd"), 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) { loadImageFixture(t, tt) })
	}
}

func TestICNSMetadataMalformed(t *testing.T) {
	for _, tt := range []imageFixture{
		{"short-magic.icns", "icns", 0, 0},
		{"short-header.icns", "icns\x00\x00", 0, 0},
		{"wrong-magic.icns", "icnX\x00\x00\x00\x10" + icnsFixture("ic08")[8:], 0, 0},
		{"bad-chunk-size.icns", func() string {
			data := []byte("icns")
			data = binary.BigEndian.AppendUint32(data, 16)
			data = append(data, "ic08"...)
			data = binary.BigEndian.AppendUint32(data, 4) // Size below the 8-byte header.
			return string(data)
		}(), 0, 0},
		{"truncated-chunk.icns", func() string {
			data := []byte("icns")
			data = binary.BigEndian.AppendUint32(data, 24)
			data = append(data, "ic08"...)
			data = binary.BigEndian.AppendUint32(data, 100) // Claims more than the file holds.
			return string(data)
		}(), 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFixture(t, tt.name, tt.raw)
			doc, err := Load(path, LoadOptions{})
			if err != nil {
				t.Fatal(err)
			}
			// A file with the .icns name but no valid magic is not an image;
			// a valid header with unusable chunks is an image of unknown size.
			if doc.Kind == Image && (doc.Width != tt.width || doc.Height != tt.height) {
				t.Errorf("Load = size %dx%d, want %dx%d", doc.Width, doc.Height, tt.width, tt.height)
			}
		})
	}
}

func TestICNSChunkSize(t *testing.T) {
	for _, tt := range []struct {
		typ           string
		width, height int
	}{
		{"icp4", 16, 16}, {"is32", 16, 16}, {"s8mk", 16, 16},
		{"icp5", 32, 32}, {"il32", 32, 32}, {"l8mk", 32, 32},
		{"icp6", 64, 64}, {"ic11", 64, 64},
		{"ic07", 128, 128}, {"ih32", 128, 128}, {"h8mk", 128, 128}, {"ic12", 128, 128},
		{"ic08", 256, 256},
		{"ic09", 512, 512}, {"it32", 512, 512}, {"t8mk", 512, 512}, {"ic13", 512, 512},
		{"ic10", 1024, 1024}, {"ic14", 1024, 1024},
		{"icnV", 0, 0}, {"", 0, 0},
	} {
		w, h := icnsChunkSize(tt.typ)
		if w != tt.width || h != tt.height {
			t.Errorf("icnsChunkSize(%q) = %dx%d, want %dx%d", tt.typ, w, h, tt.width, tt.height)
		}
	}
}

func TestMatchesImageICNS(t *testing.T) {
	if !matchesImage(".icns", []byte("icns\x00\x00\x00\x10")) {
		t.Error("matchesImage(.icns, icns header) = false")
	}
	if matchesImage(".icns", []byte(strings.Repeat("x", 16))) {
		t.Error("matchesImage(.icns, non-icns data) = true")
	}
	if matchesImage(".png", []byte("icns\x00\x00\x00\x10")) {
		t.Error("matchesImage(.png, icns data) = true")
	}
}
