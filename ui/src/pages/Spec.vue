<script setup>
import {
  Badge as UiBadge,
  Button as UiButton,
  Card as UiCard,
  CodeView,
  Drawer,
  Empty,
  LoadFailure,
  Loading,
  Notice,
  Status,
  Tabs,
} from "@sourceant/design";
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import {
  CheckCircle2,
  CircleHelp,
  ClipboardList,
  MessageSquare,
  Play,
} from "lucide-vue-next";
import {
  STATUS_LABEL,
  STATUS_MEANING,
  STATUS_TONE,
  SpecAssistant as Assistant,
  SpecCode as Code,
  SpecDocument,
  SpecFinding as Finding,
  SpecPlayer as Player,
  approval,
  filters as filtersOf,
  openFindings,
  shown as shownOf,
} from "@sourceant/design/specs";
import { api } from "~/api";


const route = useRoute();
const id = computed(() => String(route.params.id ?? ""));

const spec = ref(null);
const documentView = ref(null);
const loading = ref(true);
const failed = ref("");
const missing = ref(false);
const busy = ref(false);
const acted = ref("");
const filter = ref("all");
const TAB_IDS = ["flow", "requirements", "open", "document", "source"];
const tab = ref(
  TAB_IDS.includes(route.hash.slice(1)) ? route.hash.slice(1) : "flow",
);
const scenario = ref(
  typeof route.query.scenario === "string" ? route.query.scenario : "",
);
const talking = ref(false);
const assistant = ref(null);
const drawerAssistant = ref(null);

const wide = ref(true);
let media = null;
const measure = () => (wide.value = media?.matches ?? true);

const ir = computed(() => spec.value?.compiled ?? null);
const narration = ref(null);
let listening = 0;
const voiced = computed(() =>
  narration.value?.state === "ready" &&
  narration.value.revision === spec.value?.current_revision
    ? narration.value
    : null,
);
const clip = (name) => Promise.resolve(api.clip(id.value, name));
const approved = computed(() => Boolean(spec.value?.approved_revision));
const why = computed(() => approval(spec.value));
const open = computed(() => openFindings(spec.value?.review?.findings));
const talk = {
  conversation: (id) => api.conversation(id),
  say: (id, body, attachments) => api.say(id, body, attachments),
  revert: (id, revision) => api.revertSpec(id, revision),
};
const questions = computed(() => ir.value?.questions ?? []);
const findings = computed(() => spec.value?.review?.findings ?? []);
const errors = computed(() =>
  (ir.value?.diagnostics ?? []).filter((one) => one.severity === "error"),
);
const chips = computed(() => filtersOf(ir.value, approved.value));
const rows = computed(() => shownOf(ir.value, filter.value));
const tabs = computed(() => [
  { id: "flow", label: "Flow" },
  { id: "requirements", label: "Requirements" },
  {
    id: "open",
    label: "Open",
    count: open.value.length + questions.value.length || undefined,
  },
  { id: "document", label: "Document" },
  { id: "source", label: "Source" },
]);
const DOT = {
  success: "bg-success",
  danger: "bg-destructive",
  warning: "bg-warning",
  neutral: "bg-muted-foreground",
};

watch(tab, (value) =>
  window.history.replaceState(window.history.state, "", `#${value}`),
);

async function listen() {
  clearTimeout(listening);
  narration.value = await api.narration(id.value).catch(() => null);
  if (narration.value?.state === "running") listening = setTimeout(listen, 3000);
}

async function narrate() {
  narration.value = await api.narrate(id.value).catch((error) => ({
    state: "failed",
    error: error.message,
  }));
  if (narration.value?.state === "running") listening = setTimeout(listen, 3000);
}

async function load() {
  try {
    spec.value = await api.spec(id.value);
    listen();
    documentView.value = await api.specDocument(id.value).catch(() => null);
    failed.value = "";
    missing.value = false;
  } catch (error) {
    if (error.status === 404) missing.value = true;
    else failed.value = error.message;
  } finally {
    loading.value = false;
  }
}

async function changed(detail) {
  if (!detail) return load();
  spec.value = detail;
  documentView.value = await api.specDocument(id.value).catch(() => null);
}

async function approve() {
  if (!spec.value || busy.value || why.value) return;
  busy.value = true;
  acted.value = "";
  try {
    await api.approveSpec(id.value, spec.value.current_revision);
    await load();
  } catch (error) {
    acted.value = error.message;
  } finally {
    busy.value = false;
  }
}

async function contest(finding) {
  const index = findings.value.indexOf(finding);
  if (index < 0 || busy.value) return;
  busy.value = true;
  try {
    spec.value = await api.resolveFinding(
      id.value,
      spec.value.current_revision,
      index,
      "contested",
    );
  } catch (error) {
    acted.value = error.message;
  } finally {
    busy.value = false;
  }
}

function ask(message) {
  if (wide.value) return assistant.value?.send(message);
  talking.value = true;
  setTimeout(() => drawerAssistant.value?.send(message), 0);
}

function play(name) {
  scenario.value = name;
  tab.value = "flow";
}

const fix = (finding) =>
  ask(`Fix this finding on ${finding.target}: ${finding.text}`);
const answer = (question) =>
  ask(`Let's answer this open question: ${question.text}`);

onMounted(() => {
  media = window.matchMedia("(min-width: 1024px)");
  measure();
  media.addEventListener("change", measure);
  load();
});
onUnmounted(() => {
  media?.removeEventListener("change", measure);
  clearTimeout(listening);
});
watch(id, () => {
  loading.value = true;
  load();
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-2 border-b pb-3">
      <RouterLink
        to="/requirements"
        class="text-sm text-muted-foreground hover:text-foreground"
        >Requirements</RouterLink
      >
      <span class="text-muted-foreground" aria-hidden="true">/</span>
      <h1 class="min-w-0 truncate text-lg font-semibold" :title="id">
        {{ spec?.title ?? id }}
      </h1>
      <UiBadge
        v-if="spec"
        :variant="spec.state === 'approved' ? 'success' : 'secondary'"
      >
        {{ spec.state === "approved" ? "Approved" : "Draft" }}
      </UiBadge>
      <Status
        v-if="errors.length"
        tone="danger"
        label="Errors"
        :count="errors.length"
      />
      <Tabs
        v-if="spec && ir"
        v-model="tab"
        :tabs="tabs"
        label="Spec views"
        class="sm:ml-4"
      />
      <div v-if="spec" class="ml-auto flex items-center gap-2">
        <UiButton
          v-if="!wide"
          size="sm"
          variant="outline"
          @click="talking = true"
        >
          <MessageSquare class="mr-2 h-4 w-4" />Ask
        </UiButton>
        <UiButton
          v-if="spec.state !== 'approved'"
          size="sm"
          :disabled="busy || !!why"
          :title="why || undefined"
          @click="approve"
        >
          <CheckCircle2 class="mr-2 h-4 w-4" />Approve
        </UiButton>
      </div>
    </div>

    <LoadFailure
      v-if="failed"
      what="this spec"
      :message="failed"
      @retry="load"
    />
    <Loading v-else-if="loading" label="Opening the spec" />
    <template v-else>
      <Notice v-if="acted" tone="danger">{{ acted }}</Notice>
      <Notice v-if="spec && spec.state !== 'approved' && why" tone="warning">
        {{ why }} before it can be approved. Nothing here checks code until it
        is.
      </Notice>
      <Notice v-else-if="spec && spec.state !== 'approved'" tone="info">
        Read it, then approve. Once approved, reviews and test runs check code
        against these requirements.
      </Notice>

      <div class="grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,1fr)_400px]">
        <Empty v-if="missing || !ir" title="No spec by that name">
          <template #icon><ClipboardList class="h-8 w-8" /></template>
          Describe what <span class="font-mono">{{ id }}</span> should do to the
          assistant, or ask your coding agent to draft it. Either way it is
          drafted here for you to read and approve.
          <template v-if="!wide" #actions
            ><UiButton size="sm" @click="talking = true"
              >Describe it</UiButton
            ></template
          >
        </Empty>
        <div v-else class="flex min-h-0 flex-col gap-3">
          <div class="min-h-0 flex-1 overflow-y-auto">
            <Notice
              v-if="tab === 'flow' && narration?.state === 'running'"
              tone="info"
              class="mb-3"
            >
              Voicing the films. Voice plays once every line is recorded.
            </Notice>
            <Notice
              v-else-if="tab === 'flow' && narration?.state === 'failed'"
              tone="warning"
              class="mb-3"
            >
              {{ narration.error }}
              <template #actions
                ><UiButton size="sm" variant="outline" @click="narrate"
                  >Retry</UiButton
                ></template
              >
            </Notice>
            <Player
              v-if="tab === 'flow'"
              v-model:scenario="scenario"
              :ir="ir"
              :narration="voiced"
              :clip="clip"
            />

            <section v-else-if="tab === 'requirements'" class="space-y-3">
              <div
                class="flex flex-wrap gap-1.5"
                role="group"
                aria-label="Status"
              >
                <button
                  v-for="one in chips"
                  :key="one.id"
                  type="button"
                  :aria-pressed="filter === one.id"
                  :title="STATUS_MEANING[one.id]"
                  class="inline-flex h-8 items-center gap-2 rounded-full border px-3 text-xs transition-colors"
                  :class="
                    filter === one.id
                      ? 'border-foreground/30 bg-muted font-medium'
                      : 'hover:bg-muted/50'
                  "
                  @click="filter = one.id"
                >
                  <span
                    v-if="one.tone"
                    class="h-2 w-2 rounded-full"
                    :class="DOT[one.tone]"
                    aria-hidden="true"
                  />
                  {{ one.label
                  }}<span class="text-muted-foreground">{{ one.count }}</span>
                </button>
              </div>
              <UiCard class="divide-y">
                <div
                  v-for="one in rows"
                  :key="one.id"
                  class="grid gap-x-6 gap-y-1.5 px-4 py-3 text-sm md:grid-cols-[1fr_auto] md:items-start"
                >
                  <div class="min-w-0 space-y-1.5">
                    <p class="font-mono text-xs text-muted-foreground">
                      {{ one.id }}
                    </p>
                    <p>{{ one.text }}</p>
                    <div
                      v-if="one.scenarios?.length"
                      class="flex flex-wrap gap-1"
                    >
                      <button
                        v-for="name in one.scenarios"
                        :key="name"
                        type="button"
                        :title="`Play ${name}`"
                        class="inline-flex h-6 items-center gap-1 rounded-full bg-primary/10 px-2 font-mono text-[11px] text-primary hover:bg-primary/20"
                        @click="play(name)"
                      >
                        <Play class="h-3 w-3" aria-hidden="true" />{{ name }}
                      </button>
                    </div>
                    <Code :requirement="one" :approved="approved" />
                  </div>
                  <span :title="STATUS_MEANING[one.status]">
                    <Status
                      :tone="STATUS_TONE[one.status]"
                      :label="STATUS_LABEL[one.status]"
                    />
                  </span>
                </div>
                <p
                  v-if="!rows.length"
                  class="px-4 py-6 text-center text-sm text-muted-foreground"
                >
                  None here. Choose All to see every requirement.
                </p>
              </UiCard>
            </section>

            <section v-else-if="tab === 'open'" class="space-y-3">
              <Empty
                v-if="!open.length && !questions.length"
                title="Nothing open"
                compact
              >
                Fresh readers found nothing on this revision and the spec asks
                no questions.
              </Empty>
              <div
                v-for="question in questions"
                :key="question.id"
                class="flex gap-3 rounded-xl border p-3"
              >
                <CircleHelp
                  class="mt-0.5 h-4 w-4 shrink-0 text-primary"
                  aria-hidden="true"
                />
                <p class="min-w-0 flex-1 text-sm leading-6">
                  {{ question.text }}
                </p>
                <UiButton size="sm" class="h-7" @click="answer(question)"
                  >Answer</UiButton
                >
              </div>
              <Finding
                v-for="finding in findings"
                :key="`${finding.target}-${finding.text}`"
                :finding="finding"
                :ir="ir"
                :busy="busy"
                @fix="fix(finding)"
                @contest="contest(finding)"
              />
            </section>

            <UiCard v-else-if="tab === 'source'" class="overflow-hidden py-2">
              <CodeView
                path="spec.flow"
                :source="spec.source"
                :remarks="ir.diagnostics ?? []"
              />
            </UiCard>

            <SpecDocument
              v-else
              :ir="ir"
              :title="spec.title"
              :revision="spec.current_revision"
              :markdown="documentView?.markdown"
              @play="play"
            />
          </div>
        </div>

        <Assistant
          v-if="wide"
          :id="id"
          ref="assistant"
          :spec="spec"
          :service="talk"
          class="min-h-[420px] lg:h-full"
          @changed="changed"
          @play="play"
          @review="tab = 'open'"
        />
      </div>
    </template>

    <Drawer
      :open="talking && !wide"
      label="Assistant"
      size="lg"
      @close="talking = false"
    >
      <Assistant
        :id="id"
        ref="drawerAssistant"
        :spec="spec"
        :service="talk"
        class="h-[calc(100vh-6rem)] border-0"
        @changed="changed"
        @play="
          talking = false;
          play($event);
        "
        @review="
          talking = false;
          tab = 'open';
        "
      />
    </Drawer>
  </div>
</template>
