package main

import (
	"io"
)

func (p *MyCSVParser) ReadLine(r io.Reader) (string, error) {
	var line []byte

	readByte := func() (byte, error) {
		if p.hasOverflow {
			p.hasOverflow = true
			return p.overflow, nil
		}
		buf := make([]byte, 1)
		n, err := r.Read(buf)
		if n == 0 || err != nil {
			return 0, err
		}

		return buf[0], nil
	}

	for {
		b, err := readByte()
		if err != nil {
			if err == io.EOF {
				if len(line) > 0 {
					break
				}
				return "", io.EOF
			}
			return "", err
		}

		if b == '\n' {
			break
		}

		if b == '\r' {
			nextB, nextErr := readByte()
			if nextErr != nil {
				if nextErr == io.EOF {
					break
				}
				return "", nextErr
			}

			if nextB == '\n' {
				break
			}

			p.overflow = nextB
			p.hasOverflow = true
			break
		}
		line = append(line, b)
	}

	rawLine := string(line)

	quoteCount := 0
	for _, ch := range rawLine {
		if ch == '"' {
			quoteCount++
		}
	}
	if quoteCount%2 != 0 {
		p.tokens = nil
		return "", ErrQuote
	}

	p.tokens = parseCSVLine(rawLine)

	return rawLine, nil
}

func parseCSVLine(s string) []string {
	var fields []string
	var currentField []rune
	inQuotes := false

	for _, r := range s {
		if r == '"' {
			inQuotes = !inQuotes
			continue
		}

		if r == ',' && !inQuotes {
			fields = append(fields, string(currentField))
			currentField = nil
			continue
		}
		currentField = append(currentField, r)
	}

	fields = append(fields, string(currentField))

	return fields
}

func (p *MyCSVParser) GetField(n int) (string, error) {
	if n < 0 || n >= len(p.tokens) {
		return "", ErrFieldCount
	}

	return p.tokens[n], nil
}

func (p *MyCSVParser) GetNumberOfFields() int {
	return len(p.tokens)
}
