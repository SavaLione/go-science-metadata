package datacite

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"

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

	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 64*1024*1024)

	lineCount := 0

	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}

		lineCount++
		var dataCiteRecord DataCiteRaw

		if err := json.Unmarshal(scanner.Bytes(), &dataCiteRecord); err != nil {
			p.stats.AddExtractFailed(1)
			// fmt.Errorf("error unmarshalling line %d: %w", lineCount, err)
			continue
		}
		p.stats.AddExtracted(1)

		if !isRelevant(dataCiteRecord.Attributes.Types.ResourceTypeGeneral) {
			continue
		}

		titles := make([]string, 0, len(dataCiteRecord.Attributes.Titles))
		for _, title := range dataCiteRecord.Attributes.Titles {
			titles = append(titles, title.Title)
		}

		abstracts := make([]string, 0, len(dataCiteRecord.Attributes.Descriptions))
		for _, desc := range dataCiteRecord.Attributes.Descriptions {
			abstracts = append(abstracts, desc.Description)
		}

		authors := make([]string, 0, len(dataCiteRecord.Attributes.Creators))
		for _, creator := range dataCiteRecord.Attributes.Creators {
			if creator.Name != "" {
				authors = append(authors, creator.Name)
			}
		}

		record := domain.Record{
			ID:          dataCiteRecord.ID,
			DOI:         dataCiteRecord.Attributes.DOI,
			Titles:      titles,
			Abstracts:   abstracts,
			Authors:     authors,
			Categories:  []string{dataCiteRecord.Attributes.Types.ResourceTypeGeneral},
			UpdateDate:  fmt.Sprintf("%d", dataCiteRecord.Attributes.PublicationYear),
			ContentType: dataCiteRecord.Attributes.Types.ResourceTypeGeneral,
			Publisher:   "DataCite",
			URL:         dataCiteRecord.Attributes.URL,
			Source:      "DataCite",
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- record:
		}
	}

	return nil
}

type DataCiteRaw struct {
	ID         string             `json:"id"`
	Type       string             `json:"type"`
	Attributes DataCiteAttributes `json:"attributes"`
}

type DataCiteAttributes struct {
	DOI             string    `json:"doi"`
	Titles          []Title   `json:"titles"`
	Descriptions    []Desc    `json:"descriptions"`
	Creators        []Creator `json:"creators"`
	PublicationYear int       `json:"publicationYear"`
	URL             string    `json:"url"`

	Types struct {
		ResourceTypeGeneral string `json:"resourceTypeGeneral"`
		ResourceType        string `json:"resourceType"`
	} `json:"types"`
}

type Title struct {
	Title string `json:"title"`
	Lang  string `json:"lang,omitempty"` // Optional
}

type Desc struct {
	Description     string `json:"description"`
	DescriptionType string `json:"descriptionType"` // Like 'Abstract'
}

type Creator struct {
	Name string `json:"name"`
}

// Allow only text-based knowledge
// See: https://datacite-metadata-schema.readthedocs.io/en/4.6/properties/resourcetype/
func isRelevant(resourceType string) bool {
	switch resourceType {

	case "JournalArticle", "Preprint", "ConferencePaper",
		"Book", "BookChapter", "Dissertation",
		"Report", "DataPaper", "Text",
		"Software", "ComputationalNotebook",
		"ConferenceProceeding", "Standard":
		return true

	default:
		return false
	}
}
