<script setup lang="ts">
import { ChevronsUpDown } from "@lucide/vue";
import { useVaults } from "../../composables/useVaults";
import SidebarFooterMenu from "./SidebarFooterMenu.vue";
import { ref } from "vue";

const { activeVault } = useVaults();

const isMenuOpen = ref<boolean>(false);

const onVaultMenuClick = async () => {
  isMenuOpen.value = !isMenuOpen.value;
};
</script>

<template>
  <div class="relative p-2 flex mt-auto gap-2">
    <button
      @click="onVaultMenuClick"
      class="flex-1 w-full gap-1 bg-black/10 border border-white/10 flex justify-start items-center rounded-xl cursor-pointer hover:bg-white/5 px-3 h-8"
    >
      <ChevronsUpDown :size="16" class="min-w-4" />
      <span class="truncate">{{ activeVault?.name }}</span>
    </button>
    <SidebarFooterMenu v-if="isMenuOpen" @close="isMenuOpen = false" />
  </div>
</template>
