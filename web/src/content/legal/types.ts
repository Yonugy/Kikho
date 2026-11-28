import type { Block } from "../help/types";

// A legal page (Privacy Policy, Terms of Use), written in the same small
// block format as the help articles, so HelpBlocks renders it. See
// content/help/types.ts for the inline formatting (**bold**, `code`,
// [label](/path)).
export interface LegalDoc {
  title: string;
  blocks: Block[];
}
