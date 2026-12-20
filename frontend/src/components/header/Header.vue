<script setup lang="ts">
import { BookOpen, PenLine } from "@lucide/vue";
import { useEdit } from "../../composables/useEdit";

const editState = useEdit();
</script>

<template>
  <header
    class="bg-[#232227] h-12 rounded-2xl border border-white/10 p-2 flex justify-center items-center"
  >
    <div class="w-full flex justify-between items-center">
      <div></div>
      <button
        @click="editState = !editState"
        class="size-8 bg-black/10 border border-white/10 flex justify-center items-center rounded-xl cursor-pointer hover:bg-white/5"
      >
        <component :is="editState ? BookOpen : PenLine" :size="16" />
      </button>
    </div>
  </header>
</template>
