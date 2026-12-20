import { UUID } from "../../bindings/uuid";

export interface Base {
  id: UUID;
  createdAt: Date;
  updatedAt: Date;
}
