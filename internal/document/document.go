package document

import "time"

// Document is the durable representation produced by ingestion. Search
// postings are deliberately not part of this type; indexing is a later phase.
type Document struct {
	ID          string
	Path        string
	Filename    string
	Extension   string
	Title       string
	MIMEType    string
	ByteSize    int64
	ModifiedAt  time.Time
	ContentHash string
	Body        string
	TokenCount  int
	CreatedAt   time.Time
}
