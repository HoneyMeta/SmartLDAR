// Package kb is the regulation knowledge base. Built-in entries are generated from the legal
// parameter library (every value with its standard and clause) and from short notes written for
// this project (builtin.md); organisations add their own documents (standards they hold,
// permits, procedures), which are stored per organisation. Search is BM25 over character
// bigrams, so it needs no embedding model and works offline; answers always cite the entries.
//
// Uploaded text is untrusted: it is only ever shown or quoted, never followed as instructions.
package kb

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoneyMeta/SmartLDAR/server/params"
)

//go:embed builtin.md
var builtinNotes string

// Entry is one searchable piece: a clause or a paragraph.
type Entry struct {
	ID      string `json:"id"`
	DocID   string `json:"doc_id,omitempty"`
	Doc     string `json:"doc"`    // document title
	Source  string `json:"source"` // standard or file number
	Clause  string `json:"clause"`
	Text    string `json:"text"`
	URL     string `json:"url,omitempty"`
	Builtin bool   `json:"builtin"`
}

// Hit is a search result.
type Hit struct {
	Entry
	Score float64 `json:"score"`
}

// Store searches the built-in entries and the organisation's documents.
type Store struct {
	DB *pgxpool.Pool

	mu      sync.Mutex
	gen     uint64
	builtin []Entry
}

// Builtin returns the built-in entries.
func (s *Store) Builtin() []Entry {
	lib := params.MustLoad()
	s.mu.Lock()
	defer s.mu.Unlock()
	// Rebuilt when a standard pack is installed or removed.
	if g := lib.Generation(); s.builtin == nil || s.gen != g {
		s.builtin = append(fromParams(lib), parseNotes(builtinNotes)...)
		s.builtin = append(s.builtin, fromPacks(lib)...)
		s.gen = g
	}
	return s.builtin
}

// Search returns the k best entries for the query among built-in entries and the
// organisation's own documents.
func (s *Store) Search(ctx context.Context, orgID, query string, k int) ([]Hit, error) {
	entries := append([]Entry{}, s.Builtin()...)
	if s.DB != nil && orgID != "" {
		rows, err := s.DB.Query(ctx, `SELECT c.id::text, d.id::text, d.title, d.source, d.url, c.clause, c.body
			FROM kb_chunk c JOIN kb_doc d ON d.id = c.doc_id WHERE c.org_id = $1`, orgID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var e Entry
			if err := rows.Scan(&e.ID, &e.DocID, &e.Doc, &e.Source, &e.URL, &e.Clause, &e.Text); err != nil {
				rows.Close()
				return nil, err
			}
			entries = append(entries, e)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return Rank(entries, query, k), nil
}

// Rank scores entries against the query with BM25 (title and clause count twice).
func Rank(entries []Entry, query string, k int) []Hit {
	q := Tokens(query)
	if len(q) == 0 || len(entries) == 0 {
		return nil
	}
	docs := make([][]string, len(entries))
	df := map[string]int{}
	total := 0
	for i, e := range entries {
		head := e.Source + " " + e.Doc + " " + e.Clause
		docs[i] = append(Tokens(head+" "+head), Tokens(e.Text)...)
		total += len(docs[i])
		seen := map[string]bool{}
		for _, t := range docs[i] {
			if !seen[t] {
				seen[t] = true
				df[t]++
			}
		}
	}
	avg := float64(total) / float64(len(docs))
	const k1, b = 1.2, 0.75
	n := float64(len(docs))
	qset := map[string]bool{}
	for _, t := range q {
		qset[t] = true
	}
	hits := make([]Hit, 0, len(entries))
	for i, d := range docs {
		tf := map[string]int{}
		for _, t := range d {
			if qset[t] {
				tf[t]++
			}
		}
		score := 0.0
		for t := range qset {
			f := float64(tf[t])
			if f == 0 {
				continue
			}
			idf := math.Log(1 + (n-float64(df[t])+0.5)/(float64(df[t])+0.5))
			score += idf * f * (k1 + 1) / (f + k1*(1-b+b*float64(len(d))/avg))
		}
		if score > 0 {
			hits = append(hits, Hit{Entry: entries[i], Score: math.Round(score*1000) / 1000})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > k {
		hits = hits[:k]
	}
	return hits
}

var stop = map[string]bool{"的": true, "了": true, "是": true, "在": true, "和": true, "与": true, "或": true, "及": true, "按": true, "为": true,
	"什么": true, "多少": true, "怎么": true, "哪些": true, "如何": true, "吗": true, "呢": true}

// Tokens splits text into search terms: Latin words and numbers as they are (lower case, with
// dots kept so that clause numbers like 5.7.1 match), and Chinese as single characters and
// overlapping pairs.
func Tokens(s string) []string {
	var out []string
	var word []rune
	var han []rune
	flushWord := func() {
		if len(word) > 0 {
			w := strings.Trim(strings.ToLower(string(word)), ".")
			if w != "" {
				out = append(out, w)
			}
			word = word[:0]
		}
	}
	flushHan := func() {
		for i, r := range han {
			if c := string(r); !stop[c] {
				out = append(out, c)
			}
			if i+1 < len(han) {
				pair := string(han[i : i+2])
				if !stop[pair] {
					out = append(out, pair)
				}
			}
		}
		han = han[:0]
	}
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r):
			flushWord()
			han = append(han, r)
		case unicode.IsLetter(r) || unicode.IsDigit(r) || (r == '.' && len(word) > 0):
			flushHan()
			word = append(word, r)
		default:
			flushWord()
			flushHan()
		}
	}
	flushWord()
	flushHan()
	return out
}

// ---------------------------------------------------------------- documents of an organisation

// Doc is an uploaded document.
type Doc struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Source    string `json:"source"`
	URL       string `json:"url"`
	Chunks    int    `json:"chunks"`
	CreatedAt string `json:"created_at"`
}

// ErrEmpty is returned for a document without text.
var ErrEmpty = errors.New("文件里没有可用的文字")

// AddDoc splits text into entries and stores them for the organisation in tx.
func AddDoc(ctx context.Context, tx pgx.Tx, id, orgID, userID, title, source, url, sha string, text string, newID func() string) (int, error) {
	parts := Split(text, 700)
	if len(parts) == 0 {
		return 0, ErrEmpty
	}
	if _, err := tx.Exec(ctx, `INSERT INTO kb_doc(id, org_id, title, source, url, file_sha256, chunks, created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		id, orgID, title, source, url, sha, len(parts), userID); err != nil {
		return 0, err
	}
	for i, p := range parts {
		if _, err := tx.Exec(ctx, `INSERT INTO kb_chunk(id, doc_id, org_id, seq, clause, body) VALUES ($1,$2,$3,$4,$5,$6)`,
			newID(), id, orgID, i, p.Clause, p.Text); err != nil {
			return 0, err
		}
	}
	return len(parts), nil
}

// Part is a piece of a document.
type Part struct{ Clause, Text string }

var clauseRe = regexp.MustCompile(`^(第[一二三四五六七八九十百零\d]+[章条节]|附录\s*[A-Z]|[A-Z]?\d+(\.\d+)+|\d+\s)`)

// Split cuts text into pieces of about max characters at paragraph boundaries; a paragraph
// starting with a clause number (5.7.1, 第十条, 附录 E) starts a new piece and names it.
func Split(text string, max int) []Part {
	var out []Part
	var cur Part
	n := 0
	flush := func() {
		if t := strings.TrimSpace(cur.Text); t != "" {
			out = append(out, Part{Clause: cur.Clause, Text: t})
		}
		cur, n = Part{}, 0
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if m := clauseRe.FindString(line); m != "" && n > max/4 {
			flush()
		}
		if cur.Clause == "" {
			if m := clauseRe.FindString(line); m != "" {
				cur.Clause = strings.TrimSpace(m)
			}
		}
		l := len([]rune(line))
		if n > 0 && n+l > max {
			flush()
		}
		cur.Text += line + "\n"
		n += l
	}
	flush()
	return out
}

// TextOf extracts plain text from an upload: .txt/.md as they are, .docx from its paragraphs.
func TextOf(name string, data []byte) (string, error) {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".txt"), strings.HasSuffix(lower, ".md"):
		return string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))), nil
	case strings.HasSuffix(lower, ".docx"):
		return docxText(data)
	}
	return "", fmt.Errorf("只支持 .txt、.md、.docx 文件")
}

func docxText(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("无法读取 Word 文件")
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()
		dec := xml.NewDecoder(io.LimitReader(rc, 64<<20))
		var sb strings.Builder
		inText := false
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", fmt.Errorf("Word 文件内容无法解析")
			}
			switch t := tok.(type) {
			case xml.StartElement:
				switch t.Name.Local {
				case "t":
					inText = true
				case "tab":
					sb.WriteString(" ")
				case "br":
					sb.WriteString("\n")
				}
			case xml.EndElement:
				switch t.Name.Local {
				case "t":
					inText = false
				case "p":
					sb.WriteString("\n")
				}
			case xml.CharData:
				if inText {
					sb.Write(t)
				}
			}
		}
		return sb.String(), nil
	}
	return "", fmt.Errorf("Word 文件里没有正文")
}
