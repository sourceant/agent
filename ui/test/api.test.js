import { describe, expect, it } from 'vitest'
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
