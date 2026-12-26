import type {
  LocalConfigResourceState,
  RuleSetResource,
  StrategyGroupResource,
} from "../../types/localConfig";
import { DEFAULT_SELECTOR_TEST_URL } from "./strategyGroupEmoji";

export function emptyStrategyGroup(
  kind: "rule" | "selector" = "selector",
): StrategyGroupResource {
  return {
    id: "",
    name: "",
    kind,
    ruleOutput: "rule-set",
    ruleSetReferences: [],
    policy: { mode: kind === "rule" ? "direct" : "" },
    type: kind === "rule" ? "" : "select",
    emoji: "",
    icon: "",
    url: DEFAULT_SELECTOR_TEST_URL,
    interval: 300,
    tolerance: 50,
    strategy: "consistent-hashing",
    lazy: true,
    autoSelect: false,
    filter: { proxyTypes: [], namePatterns: [] },
    createdAt: "",
    updatedAt: "",
  };
}

export function emptyRuleSet(): RuleSetResource {
  return {
    emoji: "",
    id: "",
    name: "",
    sourceType: "inline",
    behavior: "classical",
    format: "yaml",
    url: "",
    interval: 86400,
    noResolve: false,
    platform: "",
    disabled: false,
    payloadYaml: "",
    payload: [],
    createdAt: "",
    updatedAt: "",
  };
}

export function cloneStrategyGroup(
  item: StrategyGroupResource,
): StrategyGroupResource {
  return {
    ...item,
    ruleSetReferences: item.ruleSetReferences.map((reference) => ({
      ...reference,
    })),
    policy: { ...item.policy },
    filter: {
      proxyTypes: [...item.filter.proxyTypes],
      namePatterns: [...item.filter.namePatterns],
    },
  };
}

export function isRemoteRuleSet(
  id: string,
  state: LocalConfigResourceState,
): boolean {
  return state.ruleSets.find((item) => item.id === id)?.sourceType === "http";
}

export function strategyGroupSaveBlockedKey(
  draft: StrategyGroupResource,
  state: LocalConfigResourceState,
): string {
  if (!draft.name.trim()) {
    return "resourceLibrary.saveBlocked.nameRequired";
  }
  if (
    draft.ruleOutput === "inline" &&
    draft.ruleSetReferences.some((reference) =>
      isRemoteRuleSet(reference.ruleSetId, state),
    )
  ) {
    return "resourceLibrary.saveBlocked.inlineRemoteConflict";
  }
  if (
    draft.ruleSetReferences.some((reference) =>
      state.strategyGroups.some(
        (group) =>
          group.id !== draft.id &&
          group.ruleSetReferences.some(
            (candidate) => candidate.ruleSetId === reference.ruleSetId,
          ),
      ),
    )
  ) {
    return "resourceLibrary.saveBlocked.ruleSetOwnedConflict";
  }
  if (draft.kind === "selector") {
    return draft.type !== "" ? "" : "resourceLibrary.saveBlocked.nameRequired";
  }
  if (draft.ruleSetReferences.length === 0) {
    return "resourceLibrary.saveBlocked.ruleSetRequired";
  }
  return draft.policy.mode === "direct" ||
    draft.policy.mode === "reject" ||
    draft.policy.mode === "proxy"
    ? ""
    : "resourceLibrary.saveBlocked.ruleSetRequired";
}

export function canSaveStrategyGroup(
  draft: StrategyGroupResource,
  state: LocalConfigResourceState,
): boolean {
  return strategyGroupSaveBlockedKey(draft, state) === "";
}

export function policyLabel(
  item: StrategyGroupResource,
  translate: (key: string) => string,
): string {
  if (item.policy.mode === "proxy") {
    return translate("localConfig.resources.groups.policyProxy");
  }
  if (item.policy.mode === "direct") {
    return translate("localConfig.resources.groups.policyDirect");
  }
  if (item.policy.mode === "reject") {
    return translate("localConfig.resources.groups.policyReject");
  }
  return item.policy.mode;
}

export function cloneRuleSet(item: RuleSetResource): RuleSetResource {
  return {
    ...item,
    payload: [...item.payload],
  };
}

export function strategyGroupDisplayName(item: StrategyGroupResource): string {
  const name = item.name.trim();
  return item.emoji ? `${item.emoji} ${name}` : name;
}

export function ruleSetSaveBlockedKey(draft: RuleSetResource): string {
  if (!draft.name.trim()) {
    return "resourceLibrary.saveBlocked.nameRequired";
  }
  if (draft.sourceType === "http") {
    return /^https?:\/\//iu.test(draft.url.trim())
      ? ""
      : "resourceLibrary.saveBlocked.urlRequired";
  }
  return draft.payloadYaml.trim() !== ""
    ? ""
    : "resourceLibrary.saveBlocked.payloadRequired";
}

export function canSaveRuleSet(draft: RuleSetResource): boolean {
  return ruleSetSaveBlockedKey(draft) === "";
}

export function lines(value: string): string[] {
  return value
    .split(/\r?\n/u)
    .map((line) => line.trim())
    .filter(Boolean);
}

export function formatDate(value: string, language: string): string {
  if (!value) {
    return "";
  }
  return new Intl.DateTimeFormat(language, {
    dateStyle: "short",
    timeStyle: "short",
  }).format(new Date(value));
}
