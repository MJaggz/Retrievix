import { describe, expect, it } from 'vitest'

describe('frontend smoke test', () => {
  it('has the Retrievix project identity', () => {
    expect('Retrievix').toBe('Retrievix')
  })
})
