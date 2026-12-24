import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { SearchResultCard } from './SearchResultCard'
import { StatCard } from './StatCard'

describe('dashboard components', () => {
  it('renders an accessible metric card', () => {
    const html = renderToStaticMarkup(<StatCard accent="bg-cyan-400" detail="Live documents" label="Indexed documents" value="12" />)
    expect(html).toContain('Indexed documents')
    expect(html).toContain('12')
  })

  it('renders highlighted search output and a preview action', () => {
    const html = renderToStaticMarkup(<SearchResultCard result={{ document_id: 'doc-1', title: 'Result', score: 1.2, highlight: '<mark>search</mark>' }} onPreview={() => undefined} />)
    expect(html).toContain('<mark>search</mark>')
    expect(html).toContain('Preview')
  })
})
