import { describe, expect, it } from 'vitest'
import captured from './fixtures/specs-http.json'
import { needsYou, reviewStanding, setup, standing } from '../src/specs'

const draftList = captured.draft_list.data
const approvedList = captured.approved_list.data

describe('a spec in a list', () => {
  it('waits for approval while it is a draft', () => {
    expect(standing(draftList[0])).toEqual({ tone: 'warning', text: 'Waiting for approval' })
  })

  it('leads with what fails once approved', () => {
    expect(standing(approvedList[0])).toEqual({ tone: 'danger', text: '4 failing' })
  })

  it('counts what is met when nothing fails', () => {
    const passing = { ...approvedList[0], summary: { ...approvedList[0].summary, not_met: 0 } }
    expect(standing(passing)).toEqual({ tone: 'success', text: '10 of 18 met' })
  })
})

describe('what needs you', () => {
  const running = { id: 'r1', status: 'running', title: 'Retry', repository: 'acme/shop' }
  const breaking = {
    id: 'r2',
    status: 'done',
    title: 'Charge twice',
    repository: 'acme/shop',
    outcome: { ready: false, judged: true, breaks: 1 },
  }
  const fine = { id: 'r3', status: 'done', title: 'Docs', repository: 'acme/shop', outcome: { ready: true, judged: true, breaks: 0 } }

  it('puts what stops work first and leaves out what does not need anybody', () => {
    const waiting = needsYou([running, fine, breaking], draftList)
    expect(waiting.map((one) => one.id)).toEqual(['r2', 'shoplite-checkout', 'r1'])
    expect(waiting[0].text).toBe('Breaks 1 requirement')
  })

  it('reads a review in the list by its outcome', () => {
    expect(reviewStanding(fine)).toEqual({ tone: 'success', text: 'Ready' })
    expect(reviewStanding({ status: 'done', outcome: { ready: true, judged: false, breaks: 0 } }).text).toBe('Read')
    expect(reviewStanding({ status: 'failed' }).text).toBe('Failed')
  })

  it('starts somebody new at the first thing missing', () => {
    expect(setup({ repositories: 0, model: false, specs: 0 }).label).toBe('Repositories')
    expect(setup({ repositories: 1, model: false, specs: 0 }).label).toBe('Settings')
    expect(setup({ repositories: 1, model: true, specs: 0 }).label).toBe('Requirements')
    expect(setup({ repositories: 1, model: true, specs: 1 })).toBeNull()
  })
})

describe('whether a model is chosen', () => {
  it('needs both a model and its key', async () => {
    const { default: settings } = await import('./fixtures/settings-model.json')
    const { modelChosen } = await import('../src/specs')
    expect(modelChosen(settings)).toBe(true)
    const keyless = settings.map((one) => (one.key === 'model.api_key' ? { ...one, is_set: false } : one))
    expect(modelChosen(keyless)).toBe(false)
    expect(modelChosen([])).toBe(false)
  })
})

describe('a spec changed since approval', () => {
  it('reads as changed in the list once nothing fails, and still needs somebody', async () => {
    const { default: changed } = await import('./fixtures/specs-changed-http.json')
    const overview = changed.changed_list.data[0]
    expect(overview.changed).toBe(true)
    const passing = { ...overview, summary: { ...overview.summary, not_met: 0 } }
    expect(standing(passing)).toEqual({ tone: 'warning', text: 'Changed since approval' })
    expect(needsYou([], [passing]).map((one) => one.text)).toEqual(['Changed since approval'])
  })
})
