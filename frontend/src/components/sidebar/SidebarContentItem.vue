<script setup lang="ts">
import { Trash } from "@lucide/vue";
import { useNotes } from "../../composables/useNotes";
import { Note } from "../../types/note";

defineProps<{
  note: Note;
}>();

const { deleteNote, activeNote, setActiveNote } = useNotes();

const onDeleteNote = async (note: Note) => {
  await deleteNote(note.id);

  if (activeNote.value && activeNote.value.id === note.id) {
    setActiveNote();
  }
};
</script>

<template>
  <button
    :key="note.id"
    @click="setActiveNote(note)"
    class="group min-h-8 px-3 flex justify-start items-center rounded-xl cursor-pointer truncate"
    :class="
      activeNote?.id === note.id
        ? 'bg-white/5 text-[#E6E4EF]'
        : 'hover:bg-white/5 hover:text-[#E6E4EF]'
    "
  >
    <span class="truncate flex-1 text-start">{{ note.name }}</span>
    <div
      @click.stop="onDeleteNote(note)"
      class="size-6 hidden group-hover:flex cursor-pointer hover:bg-white/5 rounded-lg"
    >
      <Trash :size="16" class="text-[#E75951] m-auto" />
    </div>
  </button>
</template>
