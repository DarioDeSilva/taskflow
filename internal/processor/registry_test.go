package processor

import "testing"

func TestGetProcessor(t *testing.T) {
	p, err := GetProcessor("image_resize")

	if err != nil {
		t.Fatal(err)
	}

	if p.Extension() != ".jpg" {
		t.Errorf("unexpected extension: %s", p.Extension())
	}

	if p.ContentType() != "image/jpeg" {
		t.Errorf("unexpected content type: %s", p.ContentType())
	}
}

func TestUnsupportedProcessor(t *testing.T) {
	_, err := GetProcessor("unknown")

	if err == nil {
		t.Fatal("expected unsupported processor error")
	}
}
