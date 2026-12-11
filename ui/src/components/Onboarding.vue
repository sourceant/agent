<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, ArrowRight } from 'lucide-vue-next'
import { Button as UiButton, Modal as UiModal } from '@sourceant/design'
import SettingsPanel from '~/components/SettingsPanel.vue'
import FolderPicker from '~/components/FolderPicker.vue'
import { useRepositories } from '~/composables/useRepositories'
import { api } from '~/api'
import { modelChosen } from '~/specs'

/* What a machine needs before any of this is useful: somewhere to read, and,
 * for the parts that propose rather than read, a model to ask.
 *
 * Asked once. A person who skips it is not asked again, because a box that
 * keeps reappearing is a box people learn to dismiss without reading. Both
 * answers live in Settings afterwards. */

const REMEMBERED = 'sourceant-onboarded'

const router = useRouter()
const { repositories, fetchRepositories } = useRepositories()
const open = ref(false)
const step = ref('folder')
const picking = ref(false)

const done = computed(() => repositories.value.length > 0)

function remember() {
  try {
    localStorage.setItem(REMEMBERED, 'yes')
  } catch {
    // A browser that refuses storage asks again. Better than not opening.
  }
  open.value = false
}

onMounted(async () => {
  let asked = null
  try {
    asked = localStorage.getItem(REMEMBERED)
  } catch {
    asked = null
  }
  if (asked) return
  // A link into a spec or a review lands on it, not behind this box.
  await router.isReady()
  if (router.currentRoute.value.path !== '/') return
  const [, settings] = await Promise.all([fetchRepositories(), api.settings().catch(() => [])])
  if (repositories.value.length && modelChosen(settings)) return remember()
  step.value = repositories.value.length ? 'model' : 'folder'
  open.value = true
})
</script>

<template>
  <UiModal :open="open" max-width="xl" @close="remember">
    <template v-if="step === 'folder'">
      <h2 class="text-lg font-semibold mb-1">Point it at some code</h2>
      <p class="text-sm text-muted-foreground mb-5">
        SourceAnt reads a folder on this machine into a graph, and keeps what you record
        about it beside the code it belongs to. Nothing leaves this machine.
      </p>
      <div class="flex items-center gap-2">
        <UiButton @click="picking = true">
          <Plus class="mr-1.5 h-3.5 w-3.5" />
          Add folder or repository
        </UiButton>
        <UiButton variant="outline" @click="step = 'model'">
          <template v-if="done">Next</template>
          <template v-else>Skip for now</template>
          <ArrowRight class="ml-1.5 h-3.5 w-3.5" />
        </UiButton>
      </div>
      <FolderPicker :open="picking" @close="picking = false" @added="fetchRepositories" />
    </template>

    <template v-else>
      <h2 class="text-lg font-semibold mb-1">Add a model and API key</h2>
      <p class="text-sm text-muted-foreground mb-5">
        Reading your code and reading what it already states about itself need no model at
        all. Proposing what nobody wrote down does. Your key stays on this machine and goes
        to that provider and nowhere else.
      </p>
      <SettingsPanel group="Model" @saved="remember" />
      <UiButton variant="ghost" class="mt-4" @click="remember">Skip for now</UiButton>
    </template>
  </UiModal>
</template>
