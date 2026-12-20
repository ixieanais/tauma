<script setup lang="ts">
import { useVaults } from "../../composables/useVaults";
import { Vault } from "../../types/vault";
import SidebarFooterMenuItem from "./SidebarFooterMenuItem.vue";

const emit = defineEmits<{
  close: [];
}>();

const { vaults, activeVault, setActiveVault } = useVaults();

const onVaultOpen = (vault: Vault) => {
  emit("close");
  setActiveVault(vault);
};

const onVaultManagerOpen = () => {
  emit("close");
  setActiveVault();
};
</script>

<template>
  <div class="absolute w-full bottom-full left-0 px-2 z-100">
    <div
      class="w-full bg-[#201F23] border border-white/10 flex flex-col rounded-xl p-2 gap-1"
    >
      <SidebarFooterMenuItem
        v-for="vault in vaults"
        :vault="vault"
        @open="onVaultOpen"
      />

      <div v-if="vaults.length > 1" class="w-full bg-white/10 h-px"></div>

      <button
        @click="onVaultManagerOpen"
        class="w-full min-h-8 hover:bg-white/5 cursor-pointer rounded-xl flex items-center px-3"
      >
        <span>Open Vault Manager</span>
      </button>
    </div>
  </div>

  <div
    @click="emit('close')"
    class="fixed inset-0 z-40 cursor-default select-none"
  ></div>
</template>
