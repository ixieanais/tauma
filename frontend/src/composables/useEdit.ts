import { ref } from "vue";

const editState = ref<boolean>(true);

export const useEdit = () => {
  return editState;
};
