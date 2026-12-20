import { HealthStatus } from "../../../bindings/tauma/backend/services/cloud/healthservice";

export const healthApi = {
  check: async (url: string) => await HealthStatus(url),
};
