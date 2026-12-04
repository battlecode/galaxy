import type {
  DebuggingTipsPageKey,
  TourneyPageKey,
  QuickStartPageKey,
  ResourcesPageKey,
  CommonIssuesPageKey,
  PageKey,
} from "./ContentStruct";

import * as BC27 from "./bc27";
import * as BC26 from "./bc26";
import * as BC25JAVA from "./bc25java";
import * as BC25PYTHON from "./bc25python";
import * as BC24 from "./bc24";
import * as BC23 from "./bc23";
import * as BC22 from "./bc22";

const bcVersions: Record<
  string,
  | typeof BC27
  | typeof BC26
  | typeof BC25JAVA
  | typeof BC25PYTHON
  | typeof BC24
  | typeof BC23
  | typeof BC22
> = {
  bc27: BC27,
  bc26: BC26,
  bc25java: BC25JAVA,
  bc25python: BC25PYTHON,
  bc24: BC24,
  bc23: BC23,
  bc22: BC22,
};

function createTextRecord<K extends PageKey>(
  key: string,
): Record<string, Partial<Record<K, string>>> {
  return Object.fromEntries(
    Object.entries(bcVersions).map(([version, content]) => [
      version,
      content[key as keyof typeof content] as Partial<Record<K, string>>,
    ]),
  ) as Record<string, Partial<Record<K, string>>>;
}

export const quickStartText = createTextRecord<QuickStartPageKey>("QUICKSTART");
export const resourcesText = createTextRecord<ResourcesPageKey>("RESOURCES");
export const tournamentsText = createTextRecord<TourneyPageKey>("TOURNAMENTS");
export const debuggingTipsText =
  createTextRecord<DebuggingTipsPageKey>("DEBUGGINGTIPS");
export const commonIssuesText =
  createTextRecord<CommonIssuesPageKey>("COMMONISSUES");
