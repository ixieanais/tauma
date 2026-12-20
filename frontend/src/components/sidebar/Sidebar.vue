<script setup lang="ts">
import SidebarContent from "./SidebarContent.vue";
import SidebarFooter from "./SidebarFooter.vue";
import SidebarHeader from "./SidebarHeader.vue";
</script>

<template>
  <aside
    class="relative max-w-3xs w-full bg-[#232227] rounded-2xl border border-white/10 flex flex-col"
  >
    <SidebarHeader />
    <SidebarContent />
    <SidebarFooter />
  </aside>
</template>
