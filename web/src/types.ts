export interface DocumentRecord {
  id: string
  title: string
  body: string
  source_uri?: string
  format: string
  mime_type: string
  byte_size: number
  token_count: number
  content_hash: string
  created_at: string
  modified_at: string
}

export interface SearchResult { document_id: string; title: string; score: number; highlight: string }
export interface SearchPage { results: SearchResult[]; page: number; per_page: number; has_more: boolean }
export interface Suggestion { term: string; document_frequency: number }
export interface IndexStats { documents: number; terms: number; generation: number; average_document_length: number }
export interface Metrics { documents_ingested: number; ingestion_errors: number; queries: number; query_errors: number; total_results: number; total_query_nanos: number }
export interface DocumentPage { documents: DocumentRecord[]; page: number; per_page: number; has_more: boolean }
export interface IngestInput { title: string; body: string; source_uri?: string; format: 'txt' | 'md' }
