import { describe, expect, it, vi } from 'vitest'
import { refusal } from '../src/api'

describe('a refused request', () => {
  it('reads the reason the core gave', () => {
    expect(refusal(409, '{"detail":"No model is chosen on this machine."}').message).toBe('No model is chosen on this machine.')
    expect(refusal(400, '{"error":"Name the repository"}').message).toBe('Name the repository')
  })

  it('says something a person can act on when the core crashed', () => {
    const failure = refusal(500, 'Internal Server Error')
    expect(failure.message).toBe('Something went wrong on this machine. The agent log says what.')
    expect(failure.status).toBe(500)
  })
})

describe('a spec at a revision', () => {
  it('asks the core for the revision a link names, and for the latest without one', async () => {
    const { api } = await import('../src/api')
    const asked = []
    vi.stubGlobal('fetch', async (path) => {
      asked.push(path)
      return { ok: true, status: 200, text: async () => '{"data":{}}' }
    })
    await api.spec('shoplite-checkout', 'abc')
    await api.specDocument('shoplite-checkout', 'abc')
    await api.narration('shoplite-checkout', 'abc')
    await api.spec('shoplite-checkout')
    expect(asked).toEqual([
      '/api/specs/shoplite-checkout?revision=abc',
      '/api/specs/shoplite-checkout/document?revision=abc',
      '/api/specs/shoplite-checkout/narration?revision=abc',
      '/api/specs/shoplite-checkout?',
    ])
    expect(api.clip('shoplite-checkout', 'HappyPath.title', 'abc')).toBe('/api/specs/shoplite-checkout/narration/HappyPath.title?revision=abc')
    vi.unstubAllGlobals()
  })
})
