<script setup lang="ts">
import Workspace from "./components/workspace/Workspace.vue";
import Welcome from "./components/welcome/Welcome.vue";
import { useVaults } from "./composables/useVaults";
import { watch } from "vue";
import { useNotes } from "./composables/useNotes";

const { activeVault } = useVaults();
const { fetchNotes, setActiveNote } = useNotes();

watch(activeVault, (vault) => {
  setActiveNote();
  if (!vault) return;
  fetchNotes();
});
</script>

<template>
  <Workspace v-if="activeVault" />
  <Welcome v-else />
</template>
