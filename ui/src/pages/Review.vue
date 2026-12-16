<script setup>
import {
  Button as UiButton,
  Card as UiCard,
  Diff,
  DotIndicator,
  Empty,
  LoadFailure,
  Loading,
  Markdown,
  Notice,
  PageHead,
  Section,
  Status,
  Tabs,
} from '@sourceant/design'
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Bug,
  CircleAlert,
  CircleCheck,
  CircleX,
  ClipboardList,
  FileCode,
  FileMinus,
  FilePen,
  FilePlus,
  FileText,
  GitCommit,
  Lightbulb,
  Loader2,
  MessageSquare,
  RotateCw,
  ShieldCheck,
  Sparkles,
  TriangleAlert,
} from 'lucide-vue-next'
import { useUp } from '~/composables/useUp'
import { api } from '~/api'
import { when } from '~/moments'
import { judged, placesOf, reviewStanding } from '~/specs'


const route = useRoute()
const router = useRouter()
const up = useUp()
const id = computed(() => String(route.params.id ?? ''))

const reading = ref(null)
const failed = ref('')
const again = ref(false)
const tab = ref('overview')
const looking = ref('')

const result = computed(() => (reading.value?.status === 'done' ? reading.value.review : null))
const where = computed(() => result.value?.where ?? null)
const files = computed(() => result.value?.changed ?? [])
const commits = computed(() => result.value?.commits ?? [])
const requirements = computed(() => judged(result.value))
const read = computed(() => result.value?.review ?? null)
const summary = computed(() => read.value?.summary ?? null)
const suggestions = computed(() => read.value?.suggestions ?? [])
const verdicts = computed(() => result.value?.verdicts ?? [])
const findings = computed(() =>
  verdicts.value.flatMap((verdict) => verdict.findings.map((finding) => ({ ...finding, skill: verdict.skill }))),
)
const unmet = computed(() => verdicts.value.filter((one) => !one.passed))
const standing = computed(() => (reading.value ? reviewStanding(reading.value) : null))
const notes = computed(() => Object.entries(read.value?.notes ?? {}).filter(([, text]) => text))
const said = computed(
  () =>
    requirements.value.length ||
    summary.value?.overview ||
    unmet.value.length ||
    summary.value?.critical_issues?.length ||
    summary.value?.key_improvements?.length ||
    suggestions.value.length,
)

const tabs = computed(() => [
  { id: 'overview', label: 'Overview' },
  { id: 'files', label: 'Files', count: files.value.length || undefined },
  { id: 'commits', label: 'Commits', count: commits.value.length || undefined },
])

const CATEGORIES = { BUG: 'danger', SECURITY: 'danger', PERFORMANCE: 'warning', REFACTOR: 'info', TEST: 'info' }
const toneOf = (category) => CATEGORIES[String(category || '').toUpperCase()] ?? 'neutral'

const notesOn = (path) => [
  ...findings.value
    .filter((one) => one.path === path)
    .map((one) => ({ ...one, from: one.skill, tone: one.severity === 'blocking' ? 'danger' : 'warning' })),
  ...suggestions.value
    .filter((one) => one.path === path)
    .map((one) => ({
      line: one.start_line,
      severity: 'suggestion',
      detail: one.comment,
      code: one.suggested_code,
      replacing: one.existing_code,
      from: one.category || 'review',
      tone: toneOf(one.category),
    })),
]
const showing = computed(() => files.value.find((file) => file.path === looking.value) ?? files.value[0] ?? null)

const pane = ref(null)
async function open(path, line) {
  looking.value = path
  tab.value = 'files'
  await nextTick()
  const row = line ? pane.value?.querySelector(`#L${line}`) : null
  if (row) row.scrollIntoView({ block: 'center' })
  else pane.value?.scrollTo({ top: 0 })
}

const broken = computed(() => requirements.value.filter((one) => one.verdict === 'breaks'))
const held = computed(() => requirements.value.filter((one) => one.verdict !== 'breaks'))
const FILE_ICON = { added: FilePlus, deleted: FileMinus }
const splitPath = (path) => {
  const at = path.lastIndexOf('/')
  return { folder: at < 0 ? '' : path.slice(0, at + 1), name: path.slice(at + 1) }
}
const FILE_TONE = { added: 'text-success', deleted: 'text-destructive' }

const ASKING_AGAIN = 1500
let asking = null
const stopAsking = () => {
  if (asking) clearTimeout(asking)
  asking = null
}

async function collect() {
  stopAsking()
  try {
    reading.value = await api.reviewed(id.value)
    failed.value = ''
  } catch (caught) {
    failed.value = caught.message
    return
  }
  if (reading.value.status === 'running') asking = setTimeout(collect, ASKING_AGAIN)
}

async function reviewAgain() {
  if (!reading.value || again.value) return
  again.value = true
  try {
    const started = await api.startReview(reading.value.repository, {
      title: reading.value.title,
      skills: (result.value?.skills ?? []).map((one) => one.id),
    })
    router.push(`/reviews/${started.id}`)
  } catch (caught) {
    failed.value = caught.message
  } finally {
    again.value = false
  }
}

watch(id, () => {
  reading.value = null
  tab.value = 'overview'
  collect()
})
onMounted(collect)
onUnmounted(stopAsking)
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <PageHead
      pillar="review"
      :title="where ? `${where.branch || 'no branch'} → ${where.against}` : reading?.title || 'Review'"
      :sub="reading?.repository || (where ? where.path.split('/').filter(Boolean).pop() : '')"
      :mono="Boolean(where)"
      :tone="standing?.tone"
    >
      <template #back>
        <UiButton variant="ghost" size="icon" aria-label="Back to reviews" @click="up('/reviews')">
          <ArrowLeft class="h-4 w-4" />
        </UiButton>
      </template>
      <template #icon><ShieldCheck class="h-6 w-6" /></template>
      <template v-if="standing" #meta>
        <Status :label="standing.text" :tone="standing.tone" :busy="reading.status === 'running'" />
        <span v-if="where">{{ where.commits }} commit{{ where.commits === 1 ? '' : 's' }} ahead</span>
        <span v-if="reading.started">{{ when(reading.started) }}</span>
      </template>
      <template v-if="reading && reading.status !== 'running'" #actions>
        <UiButton size="sm" variant="outline" :disabled="again" @click="reviewAgain">
          <Loader2 v-if="again" class="mr-2 h-4 w-4 animate-spin" />
          <RotateCw v-else class="mr-2 h-4 w-4" />Again
        </UiButton>
      </template>
    </PageHead>

    <LoadFailure v-if="failed && !reading" what="this review" :message="failed" @retry="collect" />
    <Loading v-else-if="!reading" label="Opening the review" />
    <Loading
      v-else-if="reading.status === 'running'"
      label="Reading it"
      note="This keeps going whether or not anybody is watching, and the link to it keeps working."
    />
    <Notice v-else-if="reading.status === 'failed'" tone="danger">{{ reading.error }}</Notice>

    <template v-else-if="result">
      <Notice v-if="failed" tone="danger">{{ failed }}</Notice>
      <Tabs v-model="tab" :tabs="tabs" label="What to look at" class="w-fit" />

      <div v-if="tab === 'overview'" class="min-h-0 flex-1 overflow-y-auto">
        <Empty v-if="!files.length" title="No changes" compact>
          {{ where?.branch || 'This checkout' }} matches {{ where?.against || 'its base' }}. Nothing to read.
        </Empty>
        <Empty v-else-if="!said" title="Read, not judged" compact>
          {{ result.note || 'No model was asked, so nothing was judged.' }} The changes are under Files.
        </Empty>

        <UiCard v-else class="divide-y px-5 py-1">
          <Section
            v-if="requirements.length"
            title="Requirements"
            :tone="broken.length ? 'danger' : 'success'"
            :count="requirements.length"
          >
            <template #icon><ClipboardList class="h-4 w-4" /></template>
            <div class="space-y-3">
              <article v-for="one in broken" :key="one.id" class="overflow-hidden rounded-md border">
                <header class="flex flex-wrap items-center gap-2 border-b bg-destructive/5 px-3 py-2">
                  <CircleX class="h-4 w-4 shrink-0 text-destructive" aria-hidden="true" />
                  <span class="text-sm font-semibold text-destructive">Breaks</span>
                  <code class="rounded bg-muted px-1.5 py-0.5 text-xs">{{ one.id }}</code>
                </header>
                <div class="space-y-3 px-3 py-3 text-sm">
                  <figure v-if="one.text" class="rounded-md bg-muted/50 px-3 py-2">
                    <figcaption class="mb-1 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Requirement</figcaption>
                    <blockquote class="leading-relaxed">{{ one.text }}</blockquote>
                  </figure>
                  <div>
                    <p class="mb-1 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Why</p>
                    <Markdown :source="one.reason" />
                  </div>
                  <div v-if="one.files?.length" class="flex flex-wrap items-center gap-1.5">
                    <button
                      v-for="place in placesOf(one)"
                      :key="place.label"
                      type="button"
                      class="inline-flex h-7 items-center gap-1.5 rounded-md border bg-background px-2 font-mono text-xs hover:bg-muted"
                      @click="open(place.path, place.line)"
                    >
                      <FileCode class="h-3.5 w-3.5 text-muted-foreground" aria-hidden="true" />{{ place.label }}
                    </button>
                  </div>
                </div>
              </article>

              <details v-if="held.length" class="rounded-md border" :open="!broken.length">
                <summary class="flex cursor-pointer items-center gap-2 px-3 py-2 text-sm">
                  <CircleCheck class="h-4 w-4 text-success" aria-hidden="true" />
                  <span class="font-medium">Holds</span>
                  <span class="text-muted-foreground">{{ held.length }}</span>
                </summary>
                <ul class="divide-y border-t">
                  <li v-for="one in held" :key="one.id" class="space-y-1 px-3 py-2 text-sm">
                    <code class="rounded bg-muted px-1.5 py-0.5 text-xs">{{ one.id }}</code>
                    <p v-if="one.text">{{ one.text }}</p>
                    <Markdown :source="one.reason" class="text-muted-foreground" />
                  </li>
                </ul>
              </details>
            </div>
          </Section>

          <Section v-if="summary?.overview" title="What this change does" tone="info">
            <template #icon><FileText class="h-4 w-4" /></template>
            <Markdown :source="summary.overview" />
          </Section>

          <Section v-if="unmet.length" title="Skill checks" tone="warning" :count="unmet.length" collapsible>
            <template #icon><TriangleAlert class="h-4 w-4" /></template>
            <ul class="divide-y">
              <li v-for="verdict in unmet" :key="verdict.skill" class="py-2 first:pt-0">
                <details>
                  <summary class="flex cursor-pointer items-center gap-2 text-sm">
                    <DotIndicator tone="danger" :title="`${verdict.skill} is not met`" />
                    <span class="font-medium">{{ verdict.skill }}</span>
                    <span class="min-w-0 flex-1 truncate text-muted-foreground">{{ (verdict.note || '').split('\n')[0] }}</span>
                  </summary>
                  <Markdown v-if="verdict.note" :source="verdict.note" class="mt-2 pl-5 text-sm text-muted-foreground" />
                </details>
              </li>
            </ul>
          </Section>

          <Section
            v-if="summary?.critical_issues?.length"
            title="Worth stopping for"
            tone="danger"
            :count="summary.critical_issues.length"
            collapsible
          >
            <template #icon><CircleAlert class="h-4 w-4" /></template>
            <ul class="space-y-2">
              <li v-for="(one, index) in summary.critical_issues" :key="index"><Markdown :source="one" /></li>
            </ul>
          </Section>

          <Section
            v-if="summary?.key_improvements?.length"
            title="Recommended"
            tone="warning"
            :count="summary.key_improvements.length"
            collapsible
          >
            <template #icon><Lightbulb class="h-4 w-4" /></template>
            <ul class="space-y-2">
              <li v-for="(one, index) in summary.key_improvements" :key="index"><Markdown :source="one" /></li>
            </ul>
          </Section>

          <Section v-if="suggestions.length" title="Suggestions" tone="info" :count="suggestions.length" collapsible>
            <template #icon><Bug class="h-4 w-4" /></template>
            <ul class="space-y-1.5 text-sm">
              <li v-for="(one, index) in suggestions" :key="index" class="flex gap-2">
                <DotIndicator
                  v-if="one.category"
                  :tone="toneOf(one.category)"
                  :title="one.category"
                  :label="one.category.toLowerCase()"
                  class="mt-0.5 shrink-0"
                />
                <button type="button" class="min-w-0 text-left hover:underline" @click="open(one.path, one.start_line)">
                  <span class="font-mono text-xs">{{ one.path }}:{{ one.start_line }}</span>
                  <Markdown :source="one.comment" class="text-muted-foreground" />
                </button>
              </li>
            </ul>
          </Section>

          <Section
            v-if="summary?.minor_suggestions?.length"
            title="Nice to have"
            :count="summary.minor_suggestions.length"
            collapsible
            closed
          >
            <template #icon><Sparkles class="h-4 w-4" /></template>
            <ul class="space-y-2">
              <li v-for="(one, index) in summary.minor_suggestions" :key="index"><Markdown :source="one" /></li>
            </ul>
          </Section>

          <Section
            v-for="[name, text] in notes"
            :key="name"
            :title="String(name).replace(/_/g, ' ')"
            collapsible
            closed
            class="capitalize"
          >
            <template #icon><FileText class="h-4 w-4" /></template>
            <Markdown :source="text" class="normal-case" />
          </Section>
        </UiCard>
      </div>

      <div v-else-if="tab === 'files'" class="grid min-h-0 flex-1 gap-3 lg:grid-cols-[18rem_1fr]">
        <UiCard class="flex max-h-60 min-h-0 flex-col overflow-hidden lg:max-h-none">
          <ul class="min-h-0 flex-1 overflow-y-auto py-1">
            <li v-for="file in files" :key="file.path">
              <button
                type="button"
                class="flex w-full items-center gap-2 px-3 py-1.5 text-left transition-colors"
                :class="showing?.path === file.path ? 'bg-primary/10' : 'hover:bg-muted'"
                :title="file.path"
                @click="open(file.path)"
              >
                <component
                  :is="FILE_ICON[file.change] ?? FilePen"
                  class="h-3.5 w-3.5 shrink-0"
                  :class="FILE_TONE[file.change] ?? 'text-muted-foreground'"
                  aria-hidden="true"
                />
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-sm" :class="showing?.path === file.path ? 'font-medium text-primary' : ''">{{
                    splitPath(file.path).name
                  }}</span>
                  <span class="block truncate font-mono text-[11px] text-muted-foreground">{{ splitPath(file.path).folder }}</span>
                </span>
                <span
                  v-if="notesOn(file.path).length"
                  class="inline-flex items-center gap-1 text-xs text-muted-foreground"
                >
                  <MessageSquare class="h-3 w-3" aria-hidden="true" />{{ notesOn(file.path).length }}
                </span>
              </button>
            </li>
          </ul>
        </UiCard>
        <div ref="pane" class="min-h-0 overflow-y-auto">
          <Diff
            v-if="showing"
            :key="showing.path"
            :path="showing.path"
            :patch="showing.patch"
            :change="showing.change"
            :notes="notesOn(showing.path)"
          />
          <Empty v-else title="No changes" compact>Nothing has changed in this checkout.</Empty>
        </div>
      </div>

      <div v-else class="min-h-0 flex-1 overflow-y-auto">
        <Empty v-if="!commits.length" title="Nothing committed" compact>
          Everything here is uncommitted work, which is under Files.
        </Empty>
        <UiCard v-else class="divide-y px-4 py-1">
          <div v-for="commit in commits" :key="commit.sha" class="flex items-baseline gap-2 py-2.5 text-sm">
            <GitCommit class="h-3.5 w-3.5 shrink-0 self-center text-muted-foreground" />
            <span class="min-w-0 flex-1 truncate font-medium">{{ commit.subject }}</span>
            <span class="shrink-0 font-mono text-xs text-muted-foreground">{{ commit.sha.slice(0, 8) }}</span>
            <span class="hidden shrink-0 text-xs text-muted-foreground sm:inline">{{ when(commit.at) }}</span>
          </div>
        </UiCard>
      </div>
    </template>
  </div>
</template>
