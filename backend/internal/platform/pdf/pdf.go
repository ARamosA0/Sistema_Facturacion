// Package pdf writes one-page text documents with a standard font.
// shortcut: one page of Helvetica text, no tables or images; adopt a PDF
// library when documents need layout (CPE representations, wave 2).
package pdf

import (
	"bytes"
	"fmt"

	"golang.org/x/text/encoding/charmap"
)

// maxLines fit on one A4 page below the title.
const maxLines = 45

// MaxLines lets a document that may grow cut itself to one page instead of failing.
const MaxLines = maxLines

// Text renders a title and lines on one A4 page. Characters outside
// Windows-1252 (the font's WinAnsi encoding) print as '?'.
func Text(title string, lines []string) ([]byte, error) {
	if len(lines) > maxLines {
		return nil, fmt.Errorf("pdf: %d lines do not fit on one page (max %d)", len(lines), maxLines)
	}
	var content bytes.Buffer
	content.WriteString("BT /F1 16 Tf 50 790 Td ")
	writeText(&content, title)
	content.WriteString(" Tj /F1 11 Tf 16 TL 0 -30 Td\n")
	for _, l := range lines {
		writeText(&content, l)
		content.WriteString(" Tj T*\n")
	}
	content.WriteString("ET")

	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", content.Len(), content.Bytes()),
	}
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, o := range objects {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return out.Bytes(), nil
}

// writeText writes s as a PDF literal string in Windows-1252.
func writeText(buf *bytes.Buffer, s string) {
	buf.WriteByte('(')
	for _, r := range s {
		b, ok := charmap.Windows1252.EncodeRune(r)
		switch {
		case !ok:
			b = '?'
		case b == '(' || b == ')' || b == '\\':
			buf.WriteByte('\\')
		}
		buf.WriteByte(b)
	}
	buf.WriteByte(')')
}
