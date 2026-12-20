<script setup lang="ts">
import { Home, SquarePen } from "@lucide/vue";
import { useNotes } from "../../composables/useNotes";

const { createNote, setActiveNote } = useNotes();

const goHome = () => {
  setActiveNote();
};
const newNote = () => {
  createNote();
};
</script>

<template>
  <div class="p-2 flex flex-col gap-2">
    <div class="flex gap-2 justify-center items-center">
      <button
        @click="goHome"
        class="size-8 bg-black/10 border border-white/10 flex justify-center items-center rounded-xl cursor-pointer hover:bg-white/5"
      >
        <Home :size="16" />
      </button>
      <button
        @click="newNote"
        class="size-8 bg-black/10 border border-white/10 flex justify-center items-center rounded-xl cursor-pointer hover:bg-white/5"
      >
        <SquarePen :size="16" />
      </button>
    </div>
  </div>
</template>
