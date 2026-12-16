<script setup>
import {
  Button as UiButton,
  Empty,
  Input,
  LoadFailure,
  Loading,
  Notice,
  PageHead,
  Select,
  Status,
  Table,
} from '@sourceant/design'
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { FileCode, Loader2, Search, ShieldCheck, Wand2 } from 'lucide-vue-next'
import EmptyMachine from '~/components/EmptyMachine.vue'
import { EVERY, useRepositories } from '~/composables/useRepositories'
import { api } from '~/api'
import { when } from '~/moments'
import { reviewStanding } from '~/specs'


const router = useRouter()
const { repositories, chosen, error, fetchRepositories } = useRepositories({ all: true })
const past = ref([])
const term = ref('')
const loading = ref(true)
const starting = ref('')
const hasModel = ref(false)

const columns = [
  { id: 'status', label: 'Status', width: '14rem' },
  { id: 'review', label: 'Review' },
  { id: 'repository', label: 'Repository', narrow: true },
  { id: 'started', label: 'Started', narrow: true },
]

const shown = computed(() => {
  const wanted = term.value.trim().toLowerCase()
  if (!wanted) return past.value
  return past.value.filter((one) => `${one.title ?? ''} ${one.repository ?? ''}`.toLowerCase().includes(wanted))
})
const target = computed(() => (chosen.value && chosen.value !== EVERY ? chosen.value : ''))

async function loadPast() {
  try {
    past.value = await api.reviews(target.value)
    error.value = ''
  } catch (caught) {
    error.value = caught.message
  } finally {
    loading.value = false
  }
}

async function start(useModel) {
  if (!target.value || starting.value) return
  starting.value = useModel ? 'review' : 'read'
  try {
    const started = await api.startReview(target.value, { useModel })
    router.push(`/reviews/${started.id}`)
  } catch (caught) {
    error.value = caught.message
  } finally {
    starting.value = ''
  }
}

watch(chosen, loadPast)

onMounted(async () => {
  await fetchRepositories()
  try {
    const settings = await api.settings()
    hasModel.value =
      !!settings.find((one) => one.key === 'model.name')?.value &&
      !!settings.find((one) => one.key === 'model.api_key')?.is_set
  } catch {
    hasModel.value = false
  }
  await loadPast()
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4">
    <PageHead pillar="review" title="Reviews" sub="Your work read here, before anybody else is asked to read it.">
      <template #icon><ShieldCheck class="h-6 w-6" /></template>
      <template v-if="repositories.length" #actions>
        <Select v-model="chosen" size="sm" aria-label="Repository">
          <option :value="EVERY">All repositories</option>
          <option v-for="repository in repositories" :key="repository.name" :value="repository.name">
            {{ repository.name }}
          </option>
        </Select>
        <template v-if="target">
          <UiButton size="sm" variant="outline" :disabled="!!starting" @click="start(false)">
            <Loader2 v-if="starting === 'read'" class="mr-2 h-4 w-4 animate-spin" />
            <FileCode v-else class="mr-2 h-4 w-4" />Read
          </UiButton>
          <UiButton v-if="hasModel" size="sm" :disabled="!!starting" @click="start(true)">
            <Loader2 v-if="starting === 'review'" class="mr-2 h-4 w-4 animate-spin" />
            <Wand2 v-else class="mr-2 h-4 w-4" />Review
          </UiButton>
        </template>
      </template>
    </PageHead>

    <Notice v-if="error" tone="danger">{{ error }}</Notice>
    <Notice v-if="repositories.length && !hasModel" tone="info">
      No model is chosen, so a review lists what changed and judges nothing.
      <RouterLink to="/settings?group=Model" class="font-medium underline">Choose one</RouterLink>.
    </Notice>

    <EmptyMachine v-if="!repositories.length" />
    <LoadFailure v-else-if="error && !past.length" what="reviews" :message="error" @retry="loadPast" />
    <Loading v-else-if="loading" label="Reading reviews" />
    <Empty v-else-if="!past.length" title="No reviews yet">
      <template #icon><ShieldCheck class="h-8 w-8" /></template>
      Choose a repository and press Review, run <code class="font-mono">sourceant review</code> in a checkout, or
      ask your coding agent. Uncommitted work is read too.
    </Empty>

    <template v-else>
      <div v-if="past.length > 8" class="relative w-full sm:w-64">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input v-model="term" size="sm" placeholder="Find a review" class="w-full pl-8" aria-label="Find a review" />
      </div>
      <Table :columns="columns" :rows="shown" row-key="id" label="Reviews">
        <template #status="{ row }">
          <Status class="whitespace-nowrap" :tone="reviewStanding(row).tone" :label="reviewStanding(row).text" :busy="row.status === 'running'" />
        </template>
        <template #review="{ row }">
          <RouterLink :to="`/reviews/${row.id}`" class="block max-w-md truncate font-medium hover:text-primary">
            {{ row.title || 'Unnamed' }}
          </RouterLink>
          <span v-if="row.error" class="block max-w-md truncate text-xs text-destructive">{{ row.error }}</span>
        </template>
        <template #repository="{ row }">
          <span class="font-mono text-xs text-muted-foreground">{{ row.repository }}</span>
        </template>
        <template #started="{ row }">
          <span class="text-muted-foreground">{{ when(row.started) }}</span>
        </template>
      </Table>
    </template>
  </div>
</template>
