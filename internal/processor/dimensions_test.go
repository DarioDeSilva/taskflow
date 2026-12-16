package processor

import "testing"

func TestResize(t *testing.T) {
	tests := []struct {
		name        string
		input       Dimensions
		targetWidth int
		want        Dimensions
		wantErr     bool
	}{
		{
			name:        "rectangular image",
			input:       Dimensions{Width: 4032, Height: 3024},
			targetWidth: 800,
			want:        Dimensions{Width: 800, Height: 600},
			wantErr:     false,
		},
		{
			name:        "standard image",
			input:       Dimensions{Width: 1920, Height: 1080},
			targetWidth: 1280,
			want:        Dimensions{Width: 1280, Height: 720},
			wantErr:     false,
		},
		{
			name:        "height rounds down",
			input:       Dimensions{Width: 5184, Height: 3456},
			targetWidth: 800,
			want:        Dimensions{Width: 800, Height: 533},
			wantErr:     false,
		},
		{
			name:        "square image",
			input:       Dimensions{Width: 500, Height: 500},
			targetWidth: 250,
			want:        Dimensions{Width: 250, Height: 250},
			wantErr:     false,
		},
		{
			name:        "zero target width",
			input:       Dimensions{Width: 1920, Height: 1080},
			targetWidth: 0,
			wantErr:     true,
		},
		{
			name:        "negative target width",
			input:       Dimensions{Width: 1920, Height: 1080},
			targetWidth: -100,
			wantErr:     true,
		},
		{
			name:        "zero original width",
			input:       Dimensions{Width: 0, Height: 1080},
			targetWidth: 800,
			wantErr:     true,
		},
		{
			name:        "zero original height",
			input:       Dimensions{Width: 1920, Height: 0},
			targetWidth: 800,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.input.Resize(tt.targetWidth)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestAspectRatio(t *testing.T) {
	tests := []struct {
		name    string
		input   Dimensions
		want    float64
		wantErr bool
	}{
		{
			name:    "standard image",
			input:   Dimensions{Width: 1920, Height: 1080},
			want:    16.0 / 9.0,
			wantErr: false,
		},
		{
			name:    "square image",
			input:   Dimensions{Width: 500, Height: 500},
			want:    1,
			wantErr: false,
		},
		{
			name:    "rectangular image",
			input:   Dimensions{Width: 4032, Height: 3024},
			want:    4.0 / 3.0,
			wantErr: false,
		},
		{
			name:    "zero width",
			input:   Dimensions{Width: 0, Height: 1080},
			wantErr: true,
		},
		{
			name:    "zero height",
			input:   Dimensions{Width: 1920, Height: 0},
			wantErr: true,
		},
		{
			name:    "negative width",
			input:   Dimensions{Width: -100, Height: 500},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.input.AspectRatio()

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("expected %f, got %f", tt.want, got)
			}
		})
	}
}

func BenchmarkResize(b *testing.B) {
	d := Dimensions{Width: 5184, Height: 3456}

	for b.Loop() {
		_, err := d.Resize(800)
		if err != nil {
			b.Fatal(err)
		}
	}
}
