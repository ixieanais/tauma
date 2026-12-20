<script setup lang="ts">
import CloudConnect from "./CloudConnect.vue";
import Vault from "./Vault.vue";
</script>

<template>
  <div class="p-2 flex bg-[#0E0E10] w-full min-h-screen text-sm text-[#CAC8D3]">
    <div class="flex m-auto max-w-124 w-full gap-4 max-h-55.5">
      <Vault />
      <CloudConnect />
    </div>
  </div>
</template>
