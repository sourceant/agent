<script setup>
import { Button as UiButton, Card as UiCard } from '@sourceant/design'
import { computed, ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'


const command = computed(() => `claude mcp add --transport http sourceant ${window.location.origin}/mcp`)
const copied = ref(false)

async function copy() {
  try {
    await navigator.clipboard.writeText(command.value)
    copied.value = true
    setTimeout(() => (copied.value = false), 1500)
  } catch {
    copied.value = false
  }
}
</script>

<template>
  <UiCard class="p-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h2 class="text-sm font-semibold">Connect</h2>
        <p class="text-xs text-muted-foreground">
          Then ask it to draft requirements or review your work. It answers with a link here.
        </p>
      </div>
      <UiButton size="sm" variant="outline" @click="copy">
        <component :is="copied ? Check : Copy" class="mr-2 h-3.5 w-3.5" />{{ copied ? 'Copied' : 'Copy' }}
      </UiButton>
    </div>
    <pre class="mt-3 whitespace-pre-wrap break-all rounded-md bg-muted/50 p-3 text-xs leading-5"><code>{{ command }}</code></pre>
    <RouterLink to="/settings?group=mcp" class="mt-2 inline-block text-xs text-primary hover:underline">Other clients</RouterLink>
  </UiCard>
</template>
