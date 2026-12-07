package main

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCVSkillMatchingAndInvalidPDF(t *testing.T) {
	g := newGraph([]Skill{{ID: 1, Name: "Golang"}, {ID: 2, Name: "Python"}, {ID: 3, Name: "Java"}, {ID: 4, Name: "JavaScript"}})
	text, err := cvText("resume.txt", []byte("Built tools in Go and Python. Frontend: JavaScript."))
	if err != nil {
		t.Fatal(err)
	}
	if skills := g.skillsFromCV(text); !reflect.DeepEqual(skills, []string{"Golang", "JavaScript", "Python"}) {
		t.Fatalf("unexpected skills: %q", skills)
	}
	if _, err := cvText("resume.pdf", []byte("not a PDF")); err == nil {
		t.Fatal("invalid PDF accepted")
	}
}

func TestCVTextBasedPDF(t *testing.T) {
	stream := "BT /F1 12 Tf 50 700 Td (Python and SQL) Tj ET"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
	}
	var file bytes.Buffer
	file.WriteString("%PDF-1.4\n")
	offsets := make([]int, 0, len(objects))
	for index, object := range objects {
		offsets = append(offsets, file.Len())
		fmt.Fprintf(&file, "%d 0 obj\n%s\nendobj\n", index+1, object)
	}
	xref := file.Len()
	fmt.Fprintf(&file, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&file, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&file, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	text, err := cvText("resume.pdf", file.Bytes())
	if err != nil || !strings.Contains(text, "Python and SQL") {
		t.Fatalf("PDF text: %q, %v", text, err)
	}
}
