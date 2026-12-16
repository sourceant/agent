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
import { useRoute, useRouter } from "vue-router";
import { CheckCircle2, ClipboardList, MessageSquare } from "lucide-vue-next";
import {
  STATE_LABEL,
  STATE_MEANING,
  STATE_TONE,
  SpecAssistant as Assistant,
  SpecDocument,
  SpecPlayer as Player,
  SpecRequirements,
  SpecReview,
  SpecStanding,
  SpecVoice,
  approval,
  fromApproval,
  historical,
  openCount,
  stateOf,
} from "@sourceant/design/specs";
import { api } from "~/api";

const route = useRoute();
const router = useRouter();
const id = computed(() => String(route.params.id ?? ""));
const revision = computed(() =>
  typeof route.query.revision === "string" ? route.query.revision : "",
);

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
  narration.value.revision === spec.value?.revision
    ? narration.value
    : null,
);
const clip = (name) =>
  Promise.resolve(api.clip(id.value, name, revision.value));
const approved = computed(() => Boolean(spec.value?.approved_revision));
const readonly = computed(() => historical(spec.value));
const state = computed(() => stateOf(spec.value));
const why = computed(() => approval(spec.value));
const talk = {
  conversation: (id) => api.conversation(id),
  say: (id, body, attachments) => api.say(id, body, attachments),
  revert: (id, revision) => api.revertSpec(id, revision),
};
const findings = computed(() => spec.value?.review?.findings ?? []);
const errors = computed(() =>
  (ir.value?.diagnostics ?? []).filter((one) => one.severity === "error"),
);
const tabs = computed(() => [
  { id: "flow", label: "Flow" },
  { id: "requirements", label: "Requirements" },
  { id: "open", label: "Open", count: openCount(spec.value) || undefined },
  { id: "document", label: "Document" },
  { id: "source", label: "Source" },
]);

watch(tab, (value) =>
  window.history.replaceState(window.history.state, "", `#${value}`),
);

async function listen() {
  clearTimeout(listening);
  narration.value = await api
    .narration(id.value, revision.value)
    .catch(() => null);
  if (narration.value?.state === "running") listening = setTimeout(listen, 3000);
}

async function narrate() {
  narration.value = await api
    .narrate(id.value, revision.value)
    .catch((error) => ({ state: "failed", error: error.message }));
  if (narration.value?.state === "running") listening = setTimeout(listen, 3000);
}

function voice(action) {
  if (action === "settings") router.push("/settings?group=Voice");
  else narrate();
}

async function load() {
  try {
    spec.value = await api.spec(id.value, revision.value);
    listen();
    documentView.value = await api
      .specDocument(id.value, revision.value)
      .catch(() => null);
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
  if (!spec.value || busy.value || why.value || readonly.value) return;
  busy.value = true;
  acted.value = "";
  try {
    const done = await api.approveSpec(id.value, spec.value.current_revision);
    await load();
    if (done?.narration && done.narration.state !== "running")
      narration.value = done.narration;
  } catch (error) {
    acted.value = error.message;
  } finally {
    busy.value = false;
  }
}

async function contest(finding) {
  const index = findings.value.indexOf(finding);
  if (index < 0 || busy.value || readonly.value) return;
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
const review = () => ask("Have fresh readers review this revision.");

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
watch([id, revision], () => {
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
      <UiBadge v-if="spec" :variant="STATE_TONE[state]" :title="STATE_MEANING[state]">
        {{ STATE_LABEL[state] }}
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
          v-if="!wide && !readonly"
          size="sm"
          variant="outline"
          @click="talking = true"
        >
          <MessageSquare class="mr-2 h-4 w-4" />Ask
        </UiButton>
        <UiButton
          v-if="spec.state !== 'approved' && !readonly"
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
      <SpecStanding :spec="spec">
        <template v-if="readonly" #actions>
          <RouterLink :to="`/requirements/${id}`"
            ><UiButton size="sm" variant="outline">Latest</UiButton></RouterLink
          >
        </template>
      </SpecStanding>

      <div
        class="grid min-h-0 flex-1 gap-4"
        :class="readonly ? '' : 'lg:grid-cols-[minmax(0,1fr)_400px]'"
      >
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
            <SpecVoice
              v-if="tab === 'flow'"
              :narration="narration"
              :offers="['settings', 'narrate', 'retry']"
              class="mb-3"
              @act="voice"
            />
            <Player
              v-if="tab === 'flow'"
              v-model:scenario="scenario"
              :ir="ir"
              :narration="voiced"
              :clip="clip"
            />

            <SpecRequirements
              v-else-if="tab === 'requirements'"
              v-model:filter="filter"
              :ir="ir"
              :approved="approved"
              :earlier="fromApproval(spec)"
              @play="play"
            />

            <SpecReview
              v-else-if="tab === 'open'"
              :spec="spec"
              :busy="busy"
              :readonly="readonly"
              @fix="fix"
              @contest="contest"
              @answer="answer"
              @review="review"
            />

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
              :revision="spec.revision"
              :markdown="documentView?.markdown"
              @play="play"
            />
          </div>
        </div>

        <Assistant
          v-if="wide && !readonly"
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
