import { ref } from "vue";
import type { Vault } from "../types/vault";
import { healthApi } from "../api/cloud/health";
import { vaultsApi } from "../api/system/vaults";

const vaults = ref<Vault[]>([]);
const activeVault = ref<Vault | null>(null);

export const useVaults = () => {
  const fetchVaults = async () => {
    const fecthedVaults: Vault[] = [];

    const v = await vaultsApi.getAll();
    v.forEach((vault) => {
      fecthedVaults.push({
        id: vault.id,
        name: vault.name,
        url: vault.uri,
      });
    });

    vaults.value = fecthedVaults;
  };

  const addVault = async (name: string, url: string): Promise<Vault | null> => {
    const vault = await vaultsApi.create(name, url);
    if (!vault) return null;
    fetchVaults();

    return {
      id: vault.id,
      name: vault.name,
      url: vault.uri,
    };
  };

  const removeVault = async (id: string) => {
    await vaultsApi.delete(id);

    fetchVaults();
  };

  const checkVaultConn = async (url: string) => {
    return await healthApi.check(url);
  };

  const setActiveVault = (vault: Vault | null = null) => {
    activeVault.value = vault;
  };

  return {
    vaults,
    fetchVaults,
    addVault,
    removeVault,
    checkVaultConn,
    activeVault,
    setActiveVault,
  };
};
