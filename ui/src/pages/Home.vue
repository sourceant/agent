<script setup>
import {
  Button as UiButton,
  Card as UiCard,
  Empty,
  LoadFailure,
  Loading,
  PageHead,
  Status,
} from "@sourceant/design";
import { computed, onMounted, ref } from "vue";
import { ArrowRight, ClipboardList, House, ShieldCheck } from "lucide-vue-next";
import Connect from "~/components/Connect.vue";
import { api } from "~/api";
import { when } from "~/moments";
import { needsYou, reviewStanding, setup, modelChosen } from "~/specs";


const reviews = ref([]);
const specs = ref([]);
const repositories = ref(0);
const model = ref(false);
const loading = ref(true);
const failed = ref("");

const waiting = computed(() => needsYou(reviews.value, specs.value));
const first = computed(() =>
  setup({
    repositories: repositories.value,
    model: model.value,
    specs: specs.value.length,
  }),
);
const top = computed(() => waiting.value[0] ?? null);
const rest = computed(() => waiting.value.slice(1));
const recent = computed(() => reviews.value.slice(0, 5));

async function load() {
  loading.value = true;
  failed.value = "";
  try {
    const [read, listed, settings, folders] = await Promise.all([
      api.reviews(),
      api.specs().catch(() => []),
      api.settings().catch(() => []),
      api.repositories().catch(() => []),
    ]);
    reviews.value = read ?? [];
    specs.value = listed ?? [];
    repositories.value = folders.length;
    model.value = modelChosen(settings);
  } catch (error) {
    failed.value = error.message;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="w-full space-y-6">
    <PageHead pillar="brand" title="Home" sub="What needs you on this machine.">
      <template #icon><House class="h-6 w-6" /></template>
    </PageHead>

    <LoadFailure
      v-if="failed"
      what="this machine"
      :message="failed"
      @retry="load"
    />
    <Loading v-else-if="loading" label="Reading this machine" />

    <div
      v-else
      class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_380px]"
    >
      <div class="min-w-0 space-y-6">
        <section
          v-if="first || top"
          class="rounded-2xl bg-gradient-to-br from-primary/15 via-primary/5 to-transparent p-5 shadow-sm ring-1 ring-primary/20 sm:p-6"
          aria-label="Next"
        >
          <template v-if="first">
            <h2 class="text-lg font-semibold">{{ first.title }}</h2>
            <p class="mt-1 max-w-xl text-sm text-muted-foreground">
              {{ first.detail }}
            </p>
            <RouterLink
              :to="first.to"
              class="mt-4 inline-block w-full sm:w-auto"
            >
              <UiButton class="w-full sm:w-auto"
                >{{ first.label }}<ArrowRight class="ml-2 h-4 w-4"
              /></UiButton>
            </RouterLink>
          </template>
          <template v-else>
            <Status :tone="top.tone" :label="top.text" />
            <h2 class="mt-2 text-lg font-semibold">{{ top.title }}</h2>
            <p
              v-if="top.detail"
              class="mt-1 font-mono text-xs text-muted-foreground"
            >
              {{ top.detail }}
            </p>
            <RouterLink :to="top.to" class="mt-4 inline-block w-full sm:w-auto">
              <UiButton class="w-full sm:w-auto"
                >Open<ArrowRight class="ml-2 h-4 w-4"
              /></UiButton>
            </RouterLink>
          </template>
        </section>

        <section v-if="rest.length" aria-label="Waiting">
          <h2
            class="mb-2 text-xs font-medium uppercase tracking-wider text-muted-foreground"
          >
            Waiting
          </h2>
          <UiCard class="divide-y">
            <RouterLink
              v-for="one in rest"
              :key="`${one.type}-${one.id}`"
              :to="one.to"
              class="flex items-center gap-3 px-4 py-2.5 text-sm hover:bg-muted/50"
            >
              <component
                :is="one.type === 'review' ? ShieldCheck : ClipboardList"
                class="h-4 w-4 shrink-0 text-muted-foreground"
              />
              <span class="min-w-0 flex-1 truncate font-medium">{{
                one.title
              }}</span>
              <span
                v-if="one.detail"
                class="hidden truncate font-mono text-xs text-muted-foreground sm:block"
                >{{ one.detail }}</span
              >
              <Status :tone="one.tone" :label="one.text" />
            </RouterLink>
          </UiCard>
        </section>

        <Empty v-if="!first && !top" title="Nothing waiting" compact>
          No review is stopping your work and every spec is approved. Ask your
          coding agent for a review or a new spec.
        </Empty>

        <section aria-label="Recent">
          <div class="mb-2 flex items-center justify-between">
            <h2
              class="text-xs font-medium uppercase tracking-wider text-muted-foreground"
            >
              Recent
            </h2>
            <RouterLink
              to="/reviews"
              class="text-xs text-primary hover:underline"
              >Reviews</RouterLink
            >
          </div>
          <UiCard v-if="recent.length" class="divide-y">
            <RouterLink
              v-for="one in recent"
              :key="one.id"
              :to="`/reviews/${one.id}`"
              class="flex items-center gap-3 px-4 py-2.5 text-sm hover:bg-muted/50"
            >
              <span class="min-w-0 flex-1 truncate">{{
                one.title || one.repository
              }}</span>
              <span
                class="hidden font-mono text-xs text-muted-foreground sm:block"
                >{{ one.repository }}</span
              >
              <span class="text-xs text-muted-foreground">{{
                when(one.started)
              }}</span>
              <Status
                v-bind="{
                  tone: reviewStanding(one).tone,
                  label: reviewStanding(one).text,
                }"
              />
            </RouterLink>
          </UiCard>
          <Empty v-else title="No reviews yet" compact>
            Run <code class="font-mono">sourceant review</code> in a checkout,
            or ask your coding agent to review your work.
          </Empty>
        </section>
      </div>

      <Connect class="lg:sticky lg:top-0" />
    </div>
  </div>
</template>
