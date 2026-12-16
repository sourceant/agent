<script setup>
import { Card as UiCard, Empty, LoadFailure, Loading, PageHead, Status } from '@sourceant/design'
import { onMounted, ref } from 'vue'
import { ClipboardList } from 'lucide-vue-next'
import Connect from '~/components/Connect.vue'
import { api } from '~/api'
import { when } from '~/moments'
import { standing } from '~/specs'


const specs = ref([])
const loading = ref(true)
const failed = ref('')

async function load() {
  loading.value = true
  try {
    specs.value = (await api.specs()) ?? []
    failed.value = ''
  } catch (error) {
    failed.value = error.message
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="w-full space-y-4">
    <PageHead pillar="memory" title="Requirements" sub="What the code should do, checked by every review and test run.">
      <template #icon><ClipboardList class="h-6 w-6" /></template>
    </PageHead>

    <LoadFailure v-if="failed" what="requirements" :message="failed" @retry="load" />
    <Loading v-else-if="loading" label="Reading requirements" />

    <template v-else-if="!specs.length">
      <Empty title="No requirements yet">
        <template #icon><ClipboardList class="h-8 w-8" /></template>
        Describe an area to your coding agent and ask it to draft a spec. It answers with a link to the spec here,
        where you read it and approve it. Reviews then check changes against it.
      </Empty>
      <Connect />
    </template>

    <UiCard v-else class="divide-y">
      <RouterLink
        v-for="one in specs"
        :key="one.id"
        :to="`/requirements/${one.id}`"
        class="grid gap-1 px-4 py-3 hover:bg-muted/50 sm:grid-cols-[1fr_auto] sm:items-center sm:gap-4"
      >
        <div class="min-w-0">
          <div class="truncate font-medium">{{ one.title }}</div>
          <div class="flex flex-wrap gap-x-3 text-xs text-muted-foreground">
            <span class="font-mono">{{ one.id }}</span>
            <span>{{ one.requirements }} requirement{{ one.requirements === 1 ? '' : 's' }}</span>
            <span v-if="one.questions">{{ one.questions }} question{{ one.questions === 1 ? '' : 's' }}</span>
            <span v-if="one.unlinked">{{ one.unlinked }} unlinked</span>
            <span>{{ when(one.updated_at) }}</span>
          </div>
        </div>
        <Status :tone="standing(one).tone" :label="standing(one).text" />
      </RouterLink>
    </UiCard>
  </div>
</template>
