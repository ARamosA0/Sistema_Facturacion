package pdf

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestTextWritesAStructurallyValidPDF(t *testing.T) {
	doc, err := Text("Cierre de caja", []string{"Diferencia: -S/ 5.00 (faltante)", `Año \ ñ`, "€ y ✓"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(doc, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(doc, []byte("%%EOF\n")) {
		t.Fatalf("missing header or trailer")
	}
	// Every cross-reference offset must point at its object, and startxref at the table.
	m := regexp.MustCompile(`startxref\n(\d+)\n`).FindSubmatch(doc)
	xref, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(doc[xref:], []byte("xref\n")) {
		t.Fatalf("startxref %d does not point at the xref table", xref)
	}
	entries := regexp.MustCompile(`(\d{10}) 00000 n `).FindAllSubmatch(doc[xref:], -1)
	if len(entries) != 5 {
		t.Fatalf("xref entries = %d, want 5", len(entries))
	}
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if !bytes.HasPrefix(doc[off:], []byte(fmt.Sprintf("%d 0 obj\n", i+1))) {
			t.Fatalf("xref entry %d points at %q", i+1, doc[off:off+10])
		}
	}
	// Text is WinAnsi-encoded and escaped; characters outside it print as '?'.
	for _, want := range []string{"(Cierre de caja) Tj", `(Diferencia: -S/ 5.00 \(faltante\)) Tj`, "(A\xf1o \\\\ \xf1) Tj", "(\x80 y ?) Tj"} {
		if !bytes.Contains(doc, []byte(want)) {
			t.Fatalf("content lacks %q", want)
		}
	}
	length := regexp.MustCompile(`/Length (\d+) >>\nstream\n`).FindSubmatchIndex(doc)
	n, _ := strconv.Atoi(string(doc[length[2]:length[3]]))
	if !bytes.HasPrefix(doc[length[1]+n:], []byte("\nendstream")) {
		t.Fatalf("stream /Length %d does not match the stream", n)
	}
}

func TestTextRejectsMoreLinesThanOnePage(t *testing.T) {
	if _, err := Text("x", strings.Split(strings.Repeat("l\n", maxLines), "\n")); err == nil {
		t.Fatal("want error for a document longer than one page")
	}
}
