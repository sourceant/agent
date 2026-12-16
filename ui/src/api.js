/* Everything comes from the agent. It is the process that is always up and the
 * one that knows where the indexer is listening. */

async function call(path, options = {}) {
  const response = await fetch(path, {
    ...options,
    headers: options.body ? { 'Content-Type': 'application/json' } : undefined,
  })
  const text = await response.text()
  if (!response.ok) throw refusal(response.status, text)
  return text ? JSON.parse(text) : null
}

/* Why a request failed, in a sentence. A crash answers with plain text. */
export function refusal(status, text) {
  let body = null
  try {
    body = text ? JSON.parse(text) : null
  } catch {
    body = null
  }
  const reason =
    body?.error ||
    said(body?.detail) ||
    (status >= 500 ? 'Something went wrong on this machine. The agent log says what.' : `the agent answered ${status}`)
  const failure = new Error(reason)
  failure.status = status
  return failure
}

/* The core says why in detail: a sentence, or a list of what failed validation. */
function said(detail) {
  if (typeof detail === 'string') return detail
  if (Array.isArray(detail)) return detail.map((one) => one.msg).filter(Boolean).join('; ')
  return ''
}

/* Specs come from the core as it serves them, wrapped in data. */
const data = async (path, options) => (await call(path, options))?.data

const spec = (id) => `/api/specs/${encodeURIComponent(id)}`

const query = (values) =>
  new URLSearchParams(Object.entries(values).filter(([, value]) => value !== '' && value !== false))

export const api = {
  status: () => call('/health'),
  architecture: (repository, depth = 1) => call(`/api/architecture?${query({ repository, depth })}`),
  compareArchitecture: (baseline) => call('/api/architecture/compare', { method: 'POST', body: JSON.stringify(baseline) }),

  repositories: () => call('/api/repositories'),
  addRepository: (path, name) =>
    call('/api/repositories', { method: 'POST', body: JSON.stringify({ path, name }) }),
  dropRepository: (path) =>
    call(`/api/repositories?${query({ path })}`, { method: 'DELETE' }),
  /* Update reads only what changed, which is what a watcher wants. Somebody
   * pressing a button for this means read it again: how a file is read changes
   * with the indexer, and an update pass sees an unchanged file and skips it. */
  index: (repository = '', { everything = false, update = false } = {}) =>
    call('/api/index', {
      method: 'POST',
      body: JSON.stringify({ repository, everything, update }),
    }),

  /* Where recent change has landed on what the rest of the code leans on.
   * Either fact alone says little; it is the overlap that is worth a person's
   * time, and is also the shortest list of files worth reading first. */
  attention: (repository) => call(`/api/attention?${query({ repository })}`),

  /* q narrows to what holds it, which the core does rather than the screen. */
  graph: (repository, { includeTests = false, pathPrefix = '', focus = '', depth, q = '', nodeLimit = 0 } = {}) =>
    call(`/api/graph?${query({
      repository,
      include_tests: includeTests,
      path_prefix: pathPrefix,
      focus,
      depth,
      q,
      node_limit: nodeLimit || '',
    })}`),

  /* A page of nodes, or just the count of them: total comes back whatever the
   * limit, so a screen wanting a number asks for one node. */
  nodes: (repository, { labels = [], limit = 1 } = {}) =>
    call(`/api/nodes?${query({ repository, limit })}${labels.map((one) => `&labels=${encodeURIComponent(one)}`).join('')}`),

  knowledge: (repository) => call(`/api/knowledge?${query({ repository, limit: 100 })}`),
  recordKnowledge: (item) =>
    call('/api/knowledge', { method: 'PUT', body: JSON.stringify(item) }),
  forgetKnowledge: (repository, id) =>
    call(`/api/knowledge?${query({ repository, id })}`, { method: 'DELETE' }),

  browse: (path = '', q = '') => call(`/api/browse?${query({ path, q })}`),

  /* Reading what a repository already states. Asking without recording is the
   * safe half, so a person can see what would be written before it is. */
  initialize: (repository, { dryRun = false, useModel = false } = {}) =>
    call('/api/knowledge/initialize', {
      method: 'POST',
      body: JSON.stringify({ repository, dry_run: dryRun, use_model: useModel }),
    }),

  /* The rules a team already wrote down for whatever reads their code, from
   * this machine's agent folders and from the repository's own. */
  skills: (repository = '') => call(`/api/skills?${query({ repository })}`),
  /* What a skill can be used for, read from the core so this offers the same
   * list the cloud does. */
  uses: () => call('/api/skills/uses'),
  skill: (id, repository = '') => call(`/api/skills/${id}?${query({ repository })}`),
  /* Written where this product owns the folder: a repository, so the team gets
   * it by pulling, or the machine, for what somebody wants everywhere. What
   * sits in a coding agent's own folders is read and never written. */
  recordSkill: (skill) =>
    call('/api/skills', {
      method: 'PUT',
      body: JSON.stringify({
        scope: 'repository',
        paths: [],
        applications: {},
        type: '',
        ...skill,
      }),
    }),
  forgetSkill: (repository, scope, id) =>
    call(`/api/skills?${query({ repository, scope, id })}`, { method: 'DELETE' }),

  /* Reading a checkout's own work before anybody else has been asked to. Asking
   * without a model is the free half: what changed and what bears on it, with
   * nothing judged.
   *
   * The agent runs it and holds the answer, because a review takes tens of
   * seconds and a connection held open that long loses work when anything
   * interrupts it. */
  startReview: (repository, { against = '', title = '', description = '', skills = [], useModel = true } = {}) =>
    call('/api/reviews', {
      method: 'POST',
      body: JSON.stringify({ repository, against, title, description, skills, use_model: useModel }),
    }),
  reviewed: (id) => call(`/api/reviews/${id}`),
  reviews: (repository = '') => call(`/api/reviews?${query({ repository })}`),

  specs: () => data('/api/specs'),
  spec: (id, revision = '') => data(`${spec(id)}?${query({ revision })}`),
  specDocument: (id, revision = '') => data(`${spec(id)}/document?${query({ revision })}`),
  approveSpec: (id, revision) =>
    data(`${spec(id)}/approve?narrate=1`, { method: 'POST', body: JSON.stringify({ revision }) }),
  narration: (id, revision = '') => data(`${spec(id)}/narration?${query({ revision })}`),
  narrate: (id, revision = '') => data(`${spec(id)}/narration?${query({ revision })}`, { method: 'POST', body: '{}' }),
  clip: (id, name, revision = '') => `${spec(id)}/narration/${encodeURIComponent(name)}?${query({ revision })}`,
  resolveFinding: (id, revision, index, resolution, note = '') =>
    data(`${spec(id)}/findings/${index}`, {
      method: 'POST',
      body: JSON.stringify({ revision, resolution, note }),
    }),
  revertSpec: (id, revision) =>
    data(`${spec(id)}/revert`, { method: 'POST', body: JSON.stringify({ revision }) }),
  conversation: (id) => data(`${spec(id)}/conversation`),
  say: async (id, message, attachments = []) =>
    (await data(`${spec(id)}/conversation`, {
      method: 'POST',
      body: JSON.stringify({ message, attachments }),
    })).messages,

  settings: () => call('/api/settings'),
  /* Which models can be named, and whether the key here can use one. Both come
   * from the core: it is the thing that would make the call. */
  models: () => call('/api/models'),
  checkModel: (model = '', apiKey = '', baseUrl = '') =>
    call('/api/models/check', {
      method: 'POST',
      body: JSON.stringify({ model, api_key: apiKey, base_url: baseUrl }),
    }),
  setSetting: (key, value) =>
    call('/api/settings', { method: 'PUT', body: JSON.stringify({ key, value }) }),
  resetSetting: (key) => call(`/api/settings?${query({ key })}`, { method: 'DELETE' }),
}
