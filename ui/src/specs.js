
/* One spec in a list, in a sentence: what it needs, else where it stands. */
export function standing(overview) {
  if (!overview.ok) return { tone: 'danger', text: 'Does not compile' }
  if (!overview.approved) return { tone: 'warning', text: 'Waiting for approval' }
  const failing = overview.summary?.not_met ?? 0
  if (failing) return { tone: 'danger', text: `${failing} failing` }
  if (overview.changed) return { tone: 'warning', text: 'Changed since approval' }
  const met = overview.summary?.met ?? 0
  return { tone: met ? 'success' : 'neutral', text: `${met} of ${overview.requirements} met` }
}

/* A review in one line. Not ready when a skill blocks it or it breaks an
 * approved requirement; those are the two things that stop work here. */
export function reviewStanding(reading) {
  if (reading.status === 'running') return { tone: 'info', text: 'Reading' }
  if (reading.status === 'failed') return { tone: 'danger', text: 'Failed' }
  const review = reading.review ?? {}
  const outcome = reading.outcome ?? {
    ready: review.ready !== false,
    judged: Boolean(review.review?.verdict) || (review.verdicts ?? []).length > 0,
    breaks: (review.requirements ?? []).filter((one) => one.verdict === 'breaks').length,
  }
  if (outcome.breaks)
    return { tone: 'danger', text: `Breaks ${outcome.breaks} requirement${outcome.breaks > 1 ? 's' : ''}` }
  if (!outcome.ready) return { tone: 'danger', text: 'Not ready' }
  if (!outcome.judged) return { tone: 'neutral', text: 'Read' }
  return { tone: 'success', text: 'Ready' }
}

/* What the home screen puts in front of somebody, most urgent first. Only
 * things that need them: a review still reading, a review that stops the
 * work, a spec to approve or answer, a requirement failing. */
export function needsYou(reviews, specs) {
  const out = []
  for (const reading of reviews) {
    const said = reviewStanding(reading)
    if (said.tone === 'danger' || said.tone === 'info') {
      out.push({
        type: 'review',
        id: reading.id,
        to: `/reviews/${reading.id}`,
        title: reading.title || reading.repository,
        detail: reading.repository,
        ...said,
        rank: said.tone === 'danger' ? 0 : 2,
      })
    }
  }
  for (const overview of specs) {
    const said = standing(overview)
    const questions = overview.questions ?? 0
    if (said.tone !== 'danger' && said.tone !== 'warning' && !questions) continue
    out.push({
      type: 'spec',
      id: overview.id,
      to: `/requirements/${overview.id}`,
      title: overview.title,
      detail: questions ? `${questions} open question${questions > 1 ? 's' : ''}` : '',
      ...(said.tone === 'success' || said.tone === 'neutral' ? { tone: 'warning', text: 'Questions open' } : said),
      rank: said.tone === 'danger' ? 0 : 1,
    })
  }
  return out.sort((a, b) => a.rank - b.rank)
}

/* Requirements a review judged, breaks before holds. */
/* Where a verdict points in the change: each file it names, and the lines
 * its reason cites when it names only one file. */
export function placesOf(verdict) {
  const files = verdict?.files ?? []
  const lines =
    files.length === 1
      ? [...new Set([...String(verdict.reason ?? '').matchAll(/\blines? (\d+)/gi)].map((match) => Number(match[1])))]
      : []
  if (!lines.length) return files.map((path) => ({ path, line: null, label: path }))
  const name = files[0].split('/').pop()
  return lines.map((line) => ({ path: files[0], line, label: `${name}:${line}` }))
}

export function judged(review) {
  return [...(review?.requirements ?? [])].sort(
    (a, b) => (a.verdict === 'breaks' ? 0 : 1) - (b.verdict === 'breaks' ? 0 : 1),
  )
}

/* Before anything can need somebody, the machine has to be able to read and
 * judge: a repository, then a model, then requirements to read against. */
export function setup({ repositories, model, specs }) {
  if (!repositories)
    return { title: 'Add a repository', detail: 'Reviews read a checkout on this machine.', label: 'Repositories', to: '/repositories' }
  if (!model)
    return { title: 'Choose a model', detail: 'Without one a review lists what changed but judges nothing, and specs cannot be drafted.', label: 'Settings', to: '/settings?group=Model' }
  if (!specs)
    return { title: 'Write your first requirements', detail: 'Ask your coding agent to draft a spec over MCP. It answers with a link here, where you approve it.', label: 'Requirements', to: '/requirements' }
  return null
}

/* Whether this machine can ask a model: one is named and its key is set. */
export const modelChosen = (settings) =>
  !!settings?.find((one) => one.key === 'model.name')?.value &&
  !!settings?.find((one) => one.key === 'model.api_key')?.is_set
