package ocr

import (
	"errors"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestTesseractKeepsSourceWordGeometry(t *testing.T) {
	// OCR receives physical pixels; only word rows should contribute to lines.
	input := "level\tpage_num\tblock_num\tpar_num\tline_num\tword_num\tleft\ttop\twidth\theight\tconf\ttext\n" +
		"4\t1\t1\t1\t1\t0\t0\t0\t99\t99\t-1\t\n" +
		"5\t1\t1\t1\t1\t1\t10\t20\t30\t9\t92.5\t\"read\"\n" +
		"5\t1\t1\t1\t1\t2\t44\t19\t10\t11\t94\tthis\n"
	lines, err := tesseractLines(strings.NewReader(input))
	if err != nil || len(lines) != 1 {
		t.Fatalf("lines = %v, error = %v", lines, err)
	}
	line := lines[0]
	if line.Text != `"read" this` || line.Quad[0].X != 10 || line.Quad[0].Y != 19 || line.Quad[2].X != 54 || line.Quad[2].Y != 30 {
		t.Fatalf("line = %+v", line)
	}
}

func TestTesseractNative(t *testing.T) {
	if os.Getenv("SOTTO_LINUX_NATIVE") != "1" {
		t.Skip("set SOTTO_LINUX_NATIVE=1 to run installed Tesseract")
	}
	f, err := os.Open("testdata/linux-ocr-zh-en.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Recognize(t.Context(), img)
	if err != nil || !strings.Contains(result.Text, "The weather is pleasant today.") || !strings.Contains(result.Text, "今天的天气很好") {
		t.Fatalf("OCR text = %q, error = %v", result.Text, err)
	}

	// Tesseract can exit successfully with English only when Chinese is missing.
	t.Setenv("TESSDATA_PREFIX", t.TempDir())
	if _, err := Recognize(t.Context(), img); !errors.Is(err, errTesseractModels) {
		t.Fatalf("missing models error = %v", err)
	} else if message, retry := FailureFeedback(err); !strings.Contains(message, "简体中文") || retry {
		t.Fatalf("missing models feedback = %q, retry region = %t", message, retry)
	}
}
