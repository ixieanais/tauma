<script setup lang="ts">
import { useNotes } from "../../composables/useNotes";
import SidebarContentItem from "./SidebarContentItem.vue";

const { notes } = useNotes();
</script>

<template>
  <div class="p-2 flex flex-col gap-1 overflow-auto scrollbar-thumb-[white]/10">
    <SidebarContentItem v-for="note in notes" :note="note" />
  </div>
</template>
