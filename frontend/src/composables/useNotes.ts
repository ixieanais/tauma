import { ref } from "vue";
import type { Note } from "../types/note";
import { notesApi } from "../api/cloud/notes";
import { NoteResponse } from "../../bindings/tauma/backend/models";
import { useVaults } from "./useVaults";

const notes = ref<Note[]>([]);
const activeNote = ref<Note | null>(null);

const { activeVault } = useVaults();

const genNoteTitle = (): string => {
  const baseTitle = "Untitled";

  if (!notes.value.some((note) => note.name === baseTitle)) {
    return baseTitle;
  }

  let index = 1;

  while (notes.value.some((note) => note.name === `${baseTitle} ${index}`)) {
    index++;
  }

  return `${baseTitle} ${index}`;
};

export const useNotes = () => {
  const toNote = (response: NoteResponse): Note => {
    return {
      id: response.id,
      name: response.name,
      content: response.content,
      createdAt: new Date(response.created_at),
      updatedAt: new Date(response.updated_at),
    };
  };

  const fetchNotes = async () => {
    const response = await getNotes();
    notes.value = response;
  };

  const createNote = async (content: string | null = null): Promise<void> => {
    const name = genNoteTitle();
    const url = activeVault.value?.url;
    if (!url) return;

    const response = await notesApi.create(url, { name, content });
    if (!response) return;

    fetchNotes();

    setActiveNote(toNote(response));
  };

  const getNotes = async (): Promise<Note[]> => {
    const url = activeVault.value?.url;
    if (!url) return [];

    const response = await notesApi.getAll(url);
    if (!response) return [];
    return response.map(toNote);
  };

  const updateNote = async (
    id: string,
    name: string,
    content: string | null = null,
  ): Promise<void> => {
    const url = activeVault.value?.url;
    if (!url) return;

    await notesApi.update(url, id, { name, content });
    await fetchNotes();
  };

  const deleteNote = async (id: string): Promise<void> => {
    const url = activeVault.value?.url;
    if (!url) return;

    await notesApi.delete(url, id);
    await fetchNotes();
  };

  const setActiveNote = (note: Note | null = null) => {
    activeNote.value = note;
  };

  return {
    notes,
    activeNote,
    fetchNotes,
    createNote,
    updateNote,
    deleteNote,
    setActiveNote,
  };
};
