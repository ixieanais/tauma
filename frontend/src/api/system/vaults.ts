import { VaultService } from "../../../bindings/tauma/backend/services/system";
import type { Vault } from "../../../bindings/tauma/backend/models";

export const vaultsApi = {
  create: async (name: string, uri: string): Promise<Vault | null> => {
    return await VaultService.Create({ name: name, uri: uri });
  },

  getAll: async (): Promise<Vault[]> => {
    const vaults = await VaultService.GetAll();
    if (!vaults) return [];
    return vaults;
  },

  get: async (id: string): Promise<Vault | null> => await VaultService.Get(id),

  update: async (id: string, name: string): Promise<void> =>
    await VaultService.Update(id, name),

  delete: async (id: string): Promise<void> => await VaultService.Delete(id),
};
