package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/dslipak/pdf"
)

const maxCVBytes = 4 << 20

var goLanguage = regexp.MustCompile(`(?:^|[^\p{L}\p{N}_])Go(?:$|[^\p{L}\p{N}_])`)

func (g Graph) skillsFromCV(text string) []string {
	folded := strings.ToLower(text)
	var matched []string
	for _, skill := range g.byID {
		pattern := `(?:^|[^\p{L}\p{N}_+#])` + regexp.QuoteMeta(key(skill.Name)) + `(?:$|[^\p{L}\p{N}_+#])`
		if regexp.MustCompile(pattern).MatchString(folded) || (skill.Name == "Golang" && goLanguage.MatchString(text)) {
			matched = append(matched, skill.Name)
		}
	}
	sort.Strings(matched)
	return matched
}

func cvText(name string, content []byte) (text string, err error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt":
		if !utf8.Valid(content) {
			return "", errors.New("Use a UTF-8 text file or a text-based PDF.")
		}
		return string(content), nil
	case ".pdf":
		// A malformed PDF can panic while the parser is walking its page tree.
		defer func() {
			if recover() != nil {
				text, err = "", errors.New("This PDF could not be read.")
			}
		}()
		document, err := pdf.NewReader(bytes.NewReader(content), int64(len(content)))
		if err != nil {
			return "", errors.New("This PDF could not be opened.")
		}
		if document.NumPage() < 1 || document.NumPage() > 15 {
			return "", errors.New("Choose a PDF with 1 to 15 pages.")
		}
		reader, err := document.GetPlainText()
		if err != nil {
			return "", errors.New("This PDF could not be read.")
		}
		raw, err := io.ReadAll(io.LimitReader(reader, 128<<10))
		if err != nil || strings.TrimSpace(string(raw)) == "" {
			return "", errors.New("No selectable text was found. Try a text-based PDF or TXT.")
		}
		return string(raw), nil
	default:
		return "", errors.New("Choose a text-based PDF or TXT file.")
	}
}

func (a *app) importCV(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCVBytes+(64<<10))
	if err := r.ParseMultipartForm(maxCVBytes + (64 << 10)); err != nil {
		a.render(w, r, "Choose a PDF or TXT file up to 4 MB.")
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("cv")
	if err != nil {
		a.render(w, r, "Choose a CV to import.")
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxCVBytes+1))
	if err != nil || len(raw) > maxCVBytes {
		a.render(w, r, "Choose a readable file up to 4 MB.")
		return
	}
	text, err := cvText(header.Filename, raw)
	if err != nil {
		a.render(w, r, err.Error())
		return
	}
	skills := a.graph.skillsFromCV(text)
	if len(skills) == 0 {
		a.render(w, r, "No skills from the skill graph were found in this CV.")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	profile := a.profile
	profile.CVSkills = skills
	a.save(w, r, profile)
}
