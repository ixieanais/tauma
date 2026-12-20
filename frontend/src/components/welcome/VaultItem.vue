<script setup lang="ts">
import { Cloud, Trash } from "@lucide/vue";
import type { Vault } from "../../types/vault";
import { useVaults } from "../../composables/useVaults";

const props = defineProps<{
  vault: Vault;
}>();

const { setActiveVault, removeVault, checkVaultConn } = useVaults();

const onVaultOpen = async () => {
  if (!(await checkVaultConn(props.vault.url))) {
    alert("Unable to connect to the server");
    return;
  }

  setActiveVault(props.vault);
};

const onVaultRemove = () => {
  removeVault(props.vault.id);
};
</script>

<template>
  <div
    @click="onVaultOpen"
    class="group flex px-3 py-2 gap-2 rounded-xl hover:bg-white/5 justify-center items-center cursor-pointer"
  >
    <div class="flex flex-col flex-1 gap-1 truncate">
      <div class="w-full flex gap-2 items-center">
        <Cloud :size="16" class="min-w-4" />
        <span class="truncate">{{ vault.name }}</span>
      </div>

      <span class="truncate text-xs">
        {{ vault.url }}
      </span>
    </div>

    <button
      type="button"
      @click.stop="onVaultRemove"
      class="group-hover:flex hidden justify-center items-center size-6 cursor-pointer hover:bg-white/10 rounded-md"
      aria-label="Remove vault"
    >
      <Trash :size="16" class="text-[#E75951]" />
    </button>
  </div>
</template>
