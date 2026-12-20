<script setup lang="ts">
import Editor from "../editor/Editor.vue";
import Header from "../header/Header.vue";
import Sidebar from "../sidebar/Sidebar.vue";
</script>

<template>
  <div
    class="p-(--gap) w-full h-screen bg-[#0E0E10] flex gap-(--gap) text-sm text-[#CAC8D3] overflow-hidden"
  >
    <Sidebar />
    <div class="flex flex-col flex-1 min-w-0 min-h-0 gap-(--gap)">
      <Header />
      <Editor />
    </div>
  </div>
</template>
