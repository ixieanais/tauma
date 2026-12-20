<script setup lang="ts">
import { onMounted } from "vue";
import { useVaults } from "../../composables/useVaults";
import VaultItem from "./VaultItem.vue";

const { vaults, fetchVaults } = useVaults();

onMounted(fetchVaults);
</script>

<template>
  <div
    class="bg-[#232227] flex flex-col w-60 gap-1 rounded-2xl border border-white/10 p-2 overflow-y-auto scrollbar-thumb-[white]/10"
  >
    <VaultItem v-for="vault in vaults" :vault="vault" />
  </div>
</template>
