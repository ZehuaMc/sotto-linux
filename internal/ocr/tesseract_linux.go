package ocr

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"sotto/internal/ocr/pipeline"
)

func recognizeWith(ctx context.Context, img image.Image, lang string) (Text, error) {
	models, err := tesseractModels(lang)
	if err != nil {
		return Text{}, err
	}
	var input, diagnostic bytes.Buffer
	if err := png.Encode(&input, img); err != nil {
		return Text{}, fmt.Errorf("encode image for Tesseract: %w", err)
	}
	cmd := exec.CommandContext(ctx, "tesseract", "stdin", "stdout", "-l", models, "--psm", "11", "tsv")
	cmd.Stdin, cmd.Stderr = &input, &diagnostic
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return Text{}, ctx.Err()
	}
	if err != nil {
		switch {
		case errors.Is(err, exec.ErrNotFound):
			return Text{}, fmt.Errorf("%w: %w", errTesseractUnavailable, err)
		case strings.Contains(diagnostic.String(), ".traineddata"):
			return Text{}, fmt.Errorf("%w: %w: %s", errTesseractModels, err, diagnostic.String())
		default:
			return Text{}, fmt.Errorf("run Tesseract: %w: %s", err, diagnostic.String())
		}
	}
	// Tesseract can return success while silently dropping one requested model.
	if strings.Contains(diagnostic.String(), "Failed loading language") {
		return Text{}, fmt.Errorf("%w: %s", errTesseractModels, diagnostic.String())
	}
	lines, err := tesseractLines(bytes.NewReader(output))
	if err != nil {
		return Text{}, err
	}
	return finish(Text{Engine: "tesseract", Lines: lines})
}

func tesseractModels(lang string) (string, error) {
	switch strings.ToLower(lang) {
	case "":
		return "chi_sim+eng", nil
	case "en", "en-us", "en-gb":
		return "eng", nil
	case "zh", "zh-hans", "zh-cn", "zh-sg":
		return "chi_sim", nil
	default:
		return "", fmt.Errorf("%w: %s", errTesseractLanguage, lang)
	}
}

func tesseractLines(input io.Reader) ([]pipeline.Line, error) {
	rows := bufio.NewScanner(input)
	if !rows.Scan() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("read Tesseract TSV header: %w", err)
		}
		return nil, fmt.Errorf("Tesseract returned no TSV header")
	}
	var lines []pipeline.Line
	var lineID string
	var bounds image.Rectangle
	var words []string
	flush := func() {
		if len(words) == 0 {
			return
		}
		x0, y0, x1, y1 := float64(bounds.Min.X), float64(bounds.Min.Y), float64(bounds.Max.X), float64(bounds.Max.Y)
		lines = append(lines, pipeline.Line{
			Text: strings.Join(words, " "),
			Quad: pipeline.Quad{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}},
		})
		words, bounds = words[:0], image.Rectangle{}
	}
	for rows.Scan() {
		row := strings.SplitN(rows.Text(), "\t", 12)
		if len(row) != 12 {
			return nil, fmt.Errorf("Tesseract TSV row has %d fields, want 12", len(row))
		}
		if row[0] != "5" || strings.TrimSpace(row[11]) == "" {
			continue
		}
		id := strings.Join(row[1:5], "/")
		if id != lineID {
			flush()
			lineID = id
		}
		var box [4]int
		for i := range box {
			value, err := strconv.Atoi(row[6+i])
			if err != nil {
				return nil, fmt.Errorf("read Tesseract word bounds: %w", err)
			}
			box[i] = value
		}
		bounds = bounds.Union(image.Rect(box[0], box[1], box[0]+box[2], box[1]+box[3]))
		words = append(words, row[11])
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read Tesseract TSV: %w", err)
	}
	flush()
	return lines, nil
}
