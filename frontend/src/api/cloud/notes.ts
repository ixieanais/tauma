import { NoteService } from "../../../bindings/tauma/backend/services/cloud";
import type {
  NoteRequest,
  NoteResponse,
} from "../../../bindings/tauma/backend/models";
import type { UUID } from "../../../bindings/uuid";

export const notesApi = {
  create: async (
    url: string,
    note: NoteRequest,
  ): Promise<NoteResponse | null> => await NoteService.Create(url, note),

  getAll: async (url: string): Promise<NoteResponse[] | null> =>
    await NoteService.GetAll(url),

  get: async (url: string, id: UUID): Promise<NoteResponse | null> =>
    await NoteService.Get(url, id),

  update: async (url: string, id: UUID, note: NoteRequest): Promise<void> =>
    await NoteService.Update(url, id, note),

  delete: async (url: string, id: UUID): Promise<void> =>
    await NoteService.Delete(url, id),
};
