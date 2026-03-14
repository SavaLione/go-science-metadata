package domain

import (
	"fmt"
	"strings"
)

type Record struct {
	ID          string   `json:"id"`
	DOI         string   `json:"doi,omitempty"`
	Titles      []string `json:"titles,omitempty"`
	Abstracts   []string `json:"abstracts,omitempty"`
	Authors     []string `json:"authors,omitempty"`
	Categories  []string `json:"categories,omitempty"`
	UpdateDate  string   `json:"date"`
	ContentType string   `json:"content_type"`
	Publisher   string   `json:"publisher,omitempty"`
	URL         string   `json:"url,omitempty"`
	Source      string   `json:"source,omitempty"`
}

// For debug only
func (r Record) Print() {
	fmt.Printf(
		"ID:         %s\n"+
			"DOI:        %s\n"+
			"Titles:     %s\n"+
			"Authors:    %s\n"+
			"Date:       %s\n"+
			"Type:       %s\n"+
			"Publisher:  %s\n"+
			"Source:     %s\n"+
			"URL:        %s\n"+
			"Categories: %s\n"+
			"Abstracts:  %d characters\n"+
			"------------------------------------",
		r.ID,
		r.DOI,
		strings.Join(r.Titles, " | "),
		strings.Join(r.Authors, ", "),
		r.UpdateDate,
		r.ContentType,
		r.Publisher,
		r.Source,
		r.URL,
		strings.Join(r.Categories, ", "),
		len(strings.Join(r.Abstracts, " ")),
	)
	fmt.Println()
}
