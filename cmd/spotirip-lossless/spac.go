package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

const spacMagic = "SpAC"

type spacPage struct {
	flags  byte
	frames [][]byte
	config bool
}

func spacVarintLength(first byte) int {
	switch {
	case first < 0x80:
		return 2
	case first < 0xc0:
		return 3
	case first < 0xe0:
		return 4
	default:
		return 5
	}
}

func parseSpACPage(data []byte, start int) (spacPage, int, error) {
	page := spacPage{}
	if start+6 > len(data) || string(data[start:start+4]) != spacMagic {
		return page, 0, fmt.Errorf("SpAC page header at byte %d is truncated", start)
	}
	page.flags = data[start+4]
	page.config = page.flags&0x80 != 0
	count := int(data[start+5])
	position := start + 6
	if !page.config {
		if position >= len(data) {
			return page, 0, fmt.Errorf("SpAC page at byte %d is truncated", start)
		}
		position += spacVarintLength(data[position])
	}
	sizes := make([]int, 0, count)
	accumulated := 0
	for index := 0; index < count; index++ {
		if position >= len(data) {
			return page, 0, fmt.Errorf("SpAC frame size table at byte %d is truncated", start)
		}
		value := data[position]
		position++
		accumulated += int(value)
		if value != 0xff {
			sizes = append(sizes, accumulated)
			accumulated = 0
		}
	}
	if accumulated != 0 {
		return page, 0, fmt.Errorf("SpAC frame size table at byte %d ends inside a size", start)
	}
	var prefix []byte
	if page.flags&1 != 0 {
		if position >= len(data) {
			return page, 0, fmt.Errorf("SpAC frame prefix at byte %d is truncated", start)
		}
		prefix = []byte{data[position]}
		position++
	}
	page.frames = make([][]byte, 0, len(sizes))
	for _, size := range sizes {
		if position+size > len(data) {
			return page, 0, fmt.Errorf("SpAC frame at byte %d is truncated", position)
		}
		frame := make([]byte, 0, size+len(prefix))
		frame = append(frame, prefix...)
		frame = append(frame, data[position:position+size]...)
		page.frames = append(page.frames, frame)
		position += size
	}
	if position+4 > len(data) {
		return page, 0, fmt.Errorf("SpAC checksum at byte %d is truncated", position)
	}
	return page, position + 4, nil
}

func parseSpAC(data []byte) ([][]byte, error) {
	var frames [][]byte
	offset := 0
	for {
		index := bytes.Index(data[offset:], []byte(spacMagic))
		if index < 0 {
			break
		}
		start := offset + index
		page, next, err := parseSpACPage(data, start)
		if err != nil {
			return nil, err
		}
		if !page.config {
			frames = append(frames, page.frames...)
		}
		offset = next
	}
	if len(frames) == 0 {
		return nil, errors.New("the stream contains no SpAC audio frames")
	}
	return frames, nil
}

func writeADTS(writer io.Writer, frames [][]byte) error {
	const frequencyIndex = 7
	const channels = 1
	for _, frame := range frames {
		length := len(frame) + 7
		if length > 0x1fff {
			return fmt.Errorf("SpAC frame of %d bytes is too large for ADTS", len(frame))
		}
		header := []byte{
			0xff, 0xf1,
			(1 << 6) | (frequencyIndex << 2) | (channels >> 2),
			((channels & 3) << 6) | byte((length>>11)&3),
			byte(length >> 3),
			byte((length&7)<<5) | 0x1f,
			0xfc,
		}
		if _, err := writer.Write(header); err != nil {
			return err
		}
		if _, err := writer.Write(frame); err != nil {
			return err
		}
	}
	return nil
}

func convertSpACToM4A(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	frames, err := parseSpAC(data)
	if err != nil {
		return err
	}
	adtsPath := path + ".adts"
	adts, err := os.OpenFile(adtsPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := writeADTS(adts, frames); err != nil {
		adts.Close()
		os.Remove(adtsPath)
		return err
	}
	if err := adts.Close(); err != nil {
		os.Remove(adtsPath)
		return err
	}
	defer os.Remove(adtsPath)
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return fmt.Errorf("ffmpeg is required to write AAC files: %w", err)
	}
	temporary := path + ".m4a"
	output, err := exec.Command(ffmpeg, "-y", "-loglevel", "error", "-i", adtsPath, "-c", "copy", "-f", "mp4", temporary).CombinedOutput()
	if err != nil {
		os.Remove(temporary)
		return fmt.Errorf("AAC container conversion: %w: %s", err, output)
	}
	return os.Rename(filepath.Clean(temporary), path)
}
