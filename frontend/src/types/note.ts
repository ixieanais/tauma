import type { Base } from "./base";

export interface Note extends Base {
  name: string;
  content: string | null;
}
