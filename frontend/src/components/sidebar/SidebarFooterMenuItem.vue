<script setup lang="ts">
import { useVaults } from "../../composables/useVaults";
import type { Vault } from "../../types/vault";

defineProps<{
  vault: Vault;
}>();

const { activeVault } = useVaults();

const emit = defineEmits<{
  open: [vault: Vault];
}>();
</script>

<template>
  <button
    v-if="activeVault?.id !== vault.id"
    :key="vault.id"
    @click="emit('open', vault)"
    class="w-full min-h-8 hover:bg-white/5 cursor-pointer rounded-xl flex items-center px-3"
  >
    <span class="text-start truncate">{{ vault.name }}</span>
  </button>
</template>
