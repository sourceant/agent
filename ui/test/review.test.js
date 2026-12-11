import { describe, expect, it } from 'vitest'
import captured from './fixtures/review-breaks.json'
import { placesOf } from '../src/specs'

describe('where a broken requirement points', () => {
  const [first] = captured.review.requirements

  it('links to the line its reason cites', () => {
    expect(placesOf(first)).toEqual([{ path: 'src/core/requirements/junit.py', line: 44, label: 'junit.py:44' }])
  })

  it('links to the file when no line is cited', () => {
    const quiet = captured.review.requirements.find((one) => !/\bline/i.test(one.reason))
    expect(placesOf(quiet)).toEqual(quiet.files.map((path) => ({ path, line: null, label: path })))
  })
})
