package arxiv

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/savalione/go-science-metadata/internal/archive"
	"github.com/savalione/go-science-metadata/internal/domain"
	"github.com/savalione/go-science-metadata/internal/stats"
)

type Provider struct {
	path  string
	stats stats.Collector
}

func New(path string, st stats.Collector) *Provider {
	return &Provider{
		path:  path,
		stats: st,
	}
}

func (p *Provider) Extract(ctx context.Context, out chan<- domain.Record) error {

	handler := func(ctx context.Context, filename string, r io.Reader) error {
		return p.parseStream(ctx, r, out)
	}

	if err := archive.Stream(ctx, p.path, handler); err != nil {
		return fmt.Errorf("archive stream error: %w", err)
	}

	return nil
}

func (p *Provider) parseStream(ctx context.Context, r io.Reader, out chan<- domain.Record) error {
	scanner := bufio.NewScanner(r)

	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	lineCount := 0

	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}

		lineCount++
		var arXivRecord ArxivRaw

		if err := json.Unmarshal(scanner.Bytes(), &arXivRecord); err != nil {
			p.stats.AddExtractFailed(1)
			// fmt.Errorf("error unmarshalling line %d: %w", lineCount, err)
			continue
		}
		p.stats.AddExtracted(1)

		record := domain.Record{
			ID:          arXivRecord.ID,
			DOI:         arXivRecord.DOI,
			Titles:      []string{strings.TrimSpace(arXivRecord.Title)},
			Abstracts:   []string{strings.TrimSpace(arXivRecord.Abstract)},
			Authors:     strings.Split(arXivRecord.Authors, ","),
			Categories:  strings.Fields(arXivRecord.Categories),
			UpdateDate:  arXivRecord.UpdateDate,
			ContentType: "article",
			Publisher:   "arXiv",
			URL:         "https://arxiv.org/abs/" + arXivRecord.ID,
			Source:      "arXiv",
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- record:
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error after %d lines: %w", lineCount, err)
	}

	return nil
}

type ArxivRaw struct {
	ID         string `json:"id"`
	Submitter  string `json:"submitter"`
	Authors    string `json:"authors"`
	Title      string `json:"title"`
	Comments   string `json:"comments,omitempty"`
	JournalRef string `json:"journal-ref,omitempty"`
	DOI        string `json:"doi,omitempty"`
	ReportNo   string `json:"report-no,omitempty"`
	Categories string `json:"categories"`
	License    string `json:"license,omitempty"`
	Abstract   string `json:"abstract"`
	UpdateDate string `json:"update_date"`
}
