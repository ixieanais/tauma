import { ref } from "vue";

const sidebarState = ref<boolean>(true);

export const useSidebar = () => {
  return sidebarState;
};
