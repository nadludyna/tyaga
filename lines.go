package main

import (
	"bufio"
	"io"
)

// maxLine: what's past it in one line is dropped. yt-dlp's own are far shorter: the longest, a
// long album's chapters as JSON, comes to a few tens of KB.
const maxLine = 64 * 1024

// eachLine calls f for every line a program prints, empty ones left out, until it has ended. It
// reads on whatever comes: a pipe nobody reads fills up, and the program waits for ever. (That was a
// download stuck at 0 %: bufio.Scanner gives up at a line that's too long, and ffmpeg writes its
// status as one endless line, each time over the last with \r. So a \r ends a line too.)
func eachLine(r io.Reader, f func(line string)) {
	in := bufio.NewReader(r)
	var line []byte
	for {
		c, err := in.ReadByte()
		switch {
		case err == nil && c != '\n' && c != '\r':
			if len(line) < maxLine {
				line = append(line, c)
			}
			continue
		case c == '\r' && string(line) == "ERROR: ":
			continue // yt-dlp begins some errors with one: "ERROR: \r[download] Got error: …"
		case len(line) > 0:
			f(string(line))
			line = line[:0]
		}
		if err != nil {
			return
		}
	}
}
