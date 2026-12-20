<script setup lang="ts">
import { Cloud } from "@lucide/vue";
import { ref } from "vue";
import { useVaults } from "../../composables/useVaults";

const name = ref("");
const url = ref("");

const { addVault, checkVaultConn, setActiveVault } = useVaults();

const connect = async () => {
  const nameValue = name.value.trim();
  const urlValue = url.value.trim();
  if (!nameValue || !urlValue) {
    alert('The "Name" and "URL" fields cannot be left blank');
    return;
  }

  if (!(await checkVaultConn(urlValue))) {
    alert("Unable to connect to the server");
    return;
  }

  const vault = await addVault(nameValue, urlValue);
  if (!vault) return;

  setActiveVault(vault);
};
</script>

<template>
  <div
    class="bg-[#232227] flex flex-col w-60 rounded-2xl border border-white/10 p-2 gap-4"
  >
    <div class="flex flex-col justify-center items-center gap-1">
      <div class="size-8">
        <Cloud :size="32" />
      </div>
      <span class="text-base font-semibold">Connect to cloud vault</span>
    </div>
    <input
      v-model="name"
      type="text"
      class="bg-black/10 border border-white/10 rounded-xl h-8 px-3 outline-none"
      placeholder="Name"
    />
    <input
      v-model="url"
      type="text"
      class="bg-black/10 border border-white/10 rounded-xl h-8 px-3 outline-none"
      placeholder="URL"
    />
    <button
      @click="connect"
      class="bg-[#86339F] border border-black/33 w-fit px-3 rounded-xl h-8 mx-auto cursor-pointer hover:bg-[#86339F]/75"
    >
      <span class="text-[#F3DAFF]">Connect</span>
    </button>
  </div>
</template>
