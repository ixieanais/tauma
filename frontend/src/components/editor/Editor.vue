<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch, nextTick } from "vue";
import { useEdit } from "../../composables/useEdit";
import { useNotes } from "../../composables/useNotes";
import { marked } from "marked";

const { updateNote, activeNote } = useNotes();
const editState = useEdit();

const textareaRef = ref<HTMLTextAreaElement | null>(null);
const name = ref("");

const content = computed({
  get: () => activeNote.value?.content ?? "",
  set: (value: string) => {
    if (activeNote.value) {
      activeNote.value.content = value;
    }
  },
});

interface PendingSave {
  name: string;
  content: string | null;
  timer: ReturnType<typeof setTimeout>;
}

const pendingSaves = new Map<string, PendingSave>();

const flushSave = async (id: string) => {
  const pending = pendingSaves.get(id);
  if (!pending) return;

  clearTimeout(pending.timer);
  pendingSaves.delete(id);

  await updateNote(id, pending.name, pending.content);
};

const flushAllSaves = async () => {
  await Promise.all([...pendingSaves.keys()].map((id) => flushSave(id)));
};

const onNameSave = async (value: string) => {
  const note = activeNote.value;
  if (!note) return;

  const newName = value.trim();

  if (!newName || newName == name.value) return;

  note.name = newName;
  name.value = newName;

  await updateNote(note.id, newName, note.content);
};

const onNameBlur = (value: string) => {
  if (value.trim() === name.value) return;

  onNameSave(value);
};

const onContentInput = (value: string) => {
  const note = activeNote.value;
  if (!note) return;

  note.content = value;

  const existing = pendingSaves.get(note.id);

  if (existing) {
    clearTimeout(existing.timer);
  }

  const pending: PendingSave = {
    name: note.name,
    content: value,
    timer: setTimeout(() => {
      flushSave(note.id);
    }, 1000),
  };

  pendingSaves.set(note.id, pending);
};

const parsed = computed(() => marked.parse(content.value));

watch(
  activeNote,
  async () => {
    name.value = activeNote.value?.name ?? "";

    await nextTick();
    textareaRef.value?.focus();
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  void flushAllSaves();
});
</script>

<template>
  <main
    class="bg-[#232227]/50 flex-1 min-h-0 rounded-2xl border border-white/10 px-8 py-12 overflow-y-auto scrollbar-thumb-[white]/10"
  >
    <div
      v-if="activeNote"
      class="w-full flex flex-col max-w-3xl mx-auto gap-4 min-h-full"
    >
      <input
        :value="activeNote?.name"
        @blur="onNameBlur(($event.target as HTMLInputElement).value)"
        @keydown.enter.prevent="
          onNameSave(($event.target as HTMLInputElement).value)
        "
        type="text"
        class="outline-none font-bold text-2xl text-white"
      />
      <textarea
        ref="textareaRef"
        v-if="editState"
        v-model="content"
        @input="onContentInput(($event.target as HTMLTextAreaElement).value)"
        class="field-sizing-content resize-none outline-none flex-1"
      />
      <div
        v-else
        v-html="parsed"
        class="flex-1 prose prose-sm prose-invert"
      ></div>
    </div>
  </main>
</template>
