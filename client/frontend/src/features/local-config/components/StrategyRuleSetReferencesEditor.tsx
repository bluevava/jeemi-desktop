import { flagSelectRenderers } from "../../../components/common/flagSelectRenderers";
import { FlagText } from "../../../components/common/FlagText";
import { useState } from "react";
import { Button, Select, Tooltip } from "antd";
import {
  DeleteOutlined,
  EditOutlined,
  GlobalOutlined,
  HolderOutlined,
  PlusOutlined,
} from "@ant-design/icons";
import { useTranslation } from "react-i18next";
import { FeatureHelp } from "../../../components/help/FeatureHelp";
import type {
  LocalConfigResourceState,
  RuleSetResource,
  StrategyGroupResource,
} from "../../../types/localConfig";
import { strategyGroupDisplayName } from "../resourceModel";
import {
  resourceDisplayName,
  resourcePresentation,
} from "../resourcePresentation";

export function StrategyRuleSetReferencesEditor({
  draft,
  onChange,
  state,
  onEditRuleSet,
  onCreateRuleSet,
}: {
  draft: StrategyGroupResource;
  onChange: (value: StrategyGroupResource) => void;
  state: LocalConfigResourceState;
  onEditRuleSet?: (id: string) => void;
  onCreateRuleSet?: () => void;
}) {
  const { t } = useTranslation();
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null);
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null);
  const used = new Set(draft.ruleSetReferences.map((item) => item.ruleSetId));
  const ruleSetsById = new Map(state.ruleSets.map((item) => [item.id, item]));
  const ownerByRuleSet = new Map<string, StrategyGroupResource>();
  for (const group of state.strategyGroups) {
    if (group.id === draft.id) {
      continue;
    }
    for (const reference of group.ruleSetReferences) {
      ownerByRuleSet.set(reference.ruleSetId, group);
    }
  }

  const ruleSetMeta = (item: RuleSetResource) => {
    const parts = [
      t(`resourceLibrary.sourceShort.${item.sourceType}`),
      t(`resourceLibrary.behaviorShort.${item.behavior}`),
      item.sourceType === "inline"
        ? t("resourceLibrary.ruleItemsCount", { count: item.payload.length })
        : item.format.toUpperCase(),
    ];
    if (item.platform) {
      parts.push(t(`offlineConfig.platforms.${item.platform}`));
    }
    if (item.noResolve) {
      parts.push("no-resolve");
    }
    return parts.join(" · ");
  };

  const remaining = state.ruleSets.filter((item) => !used.has(item.id));
  const availableItems = remaining.filter(
    (item) =>
      !ownerByRuleSet.has(item.id) &&
      (draft.ruleOutput !== "inline" || item.sourceType === "inline"),
  );
  const incompatibleItems = remaining.filter(
    (item) =>
      !ownerByRuleSet.has(item.id) &&
      draft.ruleOutput === "inline" &&
      item.sourceType === "http",
  );
  const ownedItems = remaining.filter((item) => ownerByRuleSet.has(item.id));

  const groupedOptions = [
    ...(availableItems.length
      ? [
          {
            label: t("localConfig.resources.groups.optGroupAvailable"),
            options: availableItems.map((item) => ({
              value: item.id,
              label: `${resourceDisplayName(item)} · ${t(`resourceLibrary.behaviorShort.${item.behavior}`)}`,
            })),
          },
        ]
      : []),
    ...(incompatibleItems.length
      ? [
          {
            label: t("localConfig.resources.groups.optGroupIncompatible"),
            options: incompatibleItems.map((item) => ({
              value: item.id,
              label: `${resourceDisplayName(item)} · ${t(`resourceLibrary.sourceShort.${item.sourceType}`)}`,
              disabled: true,
            })),
          },
        ]
      : []),
    ...(ownedItems.length
      ? [
          {
            label: t("localConfig.resources.groups.optGroupOwned"),
            options: ownedItems.map((item) => ({
              value: item.id,
              label: t("localConfig.resources.groups.ruleSetOwned", {
                name: resourceDisplayName(item),
                owner: strategyGroupDisplayName(ownerByRuleSet.get(item.id)!),
              }),
              disabled: true,
            })),
          },
        ]
      : []),
  ];

  const moveReference = (from: number, to: number) => {
    if (from === to || from < 0 || to < 0) {
      return;
    }
    const next = [...draft.ruleSetReferences];
    const [moved] = next.splice(from, 1);
    next.splice(to, 0, moved);
    onChange({ ...draft, ruleSetReferences: next });
  };

  return (
    <section className="strategy-rule-set-editor">
      <div className="strategy-rule-set-heading">
        <div>
          <ResourceFieldLabel
            helpBase="localConfig.resources.groups.help.ruleSets"
            label={t("localConfig.resources.groups.ruleSets")}
            strong
          />
        </div>
        <div className="strategy-rule-set-controls">
          <Select<string>
            {...flagSelectRenderers}
            showSearch
            optionFilterProp="label"
            className="strategy-rule-set-picker"
            disabled={groupedOptions.length === 0}
            onSelect={(ruleSetId) =>
              onChange({
                ...draft,
                ruleSetReferences: [...draft.ruleSetReferences, { ruleSetId }],
              })
            }
            options={groupedOptions}
            placeholder={t("localConfig.resources.groups.addRuleSetPlaceholder")}
            suffixIcon={<PlusOutlined />}
            value={undefined}
          />
          {state.ruleSets.length === 0 && onCreateRuleSet ? (
            <Button icon={<PlusOutlined />} onClick={onCreateRuleSet}>
              {t("localConfig.resources.groups.createRuleSetShortcut")}
            </Button>
          ) : null}
        </div>
      </div>
      {draft.ruleSetReferences.length > 0 ? (
        <div className="strategy-rule-set-list">
          {draft.ruleSetReferences.map((reference, index) => {
            const rule = ruleSetsById.get(reference.ruleSetId);
            const presentation = rule
              ? resourcePresentation(rule)
              : { emoji: "", displayName: reference.ruleSetId };
            const tone = rule?.sourceType === "http" ? "http" : "inline";
            const dropPosition =
              dragOverIndex === index &&
              draggedIndex !== null &&
              draggedIndex !== index
                ? draggedIndex > index
                  ? " is-drop-before"
                  : " is-drop-after"
                : "";
            return (
              <div
                className={`strategy-rule-set-row${rule?.disabled ? " is-disabled" : ""}${draggedIndex === index ? " is-dragging" : ""}${dropPosition}`}
                draggable
                key={`${reference.ruleSetId}-${index}`}
                onDragEnd={() => {
                  setDraggedIndex(null);
                  setDragOverIndex(null);
                }}
                onDragOver={(event) => {
                  event.preventDefault();
                  if (dragOverIndex !== index) setDragOverIndex(index);
                }}
                onDragStart={() => setDraggedIndex(index)}
                onDrop={() => {
                  if (draggedIndex !== null) {
                    moveReference(draggedIndex, index);
                  }
                  setDraggedIndex(null);
                  setDragOverIndex(null);
                }}
              >
                <HolderOutlined className="strategy-drag-handle" />
                <span className="ordered-row-index">{index + 1}</span>
                <span className="local-config-ordered-group-icon">
                  {presentation.emoji ? (
                    <FlagText>{presentation.emoji}</FlagText>
                  ) : (
                    <GlobalOutlined />
                  )}
                </span>
                <div className="strategy-rule-set-copy">
                  <div className="local-config-ordered-group-title">
                    <strong>
                      <FlagText>{presentation.displayName}</FlagText>
                    </strong>
                    {rule ? (
                      <span className={`resource-kind-badge tone-${tone}`}>
                        {t(`resourceLibrary.sourceShort.${rule.sourceType}`)}
                      </span>
                    ) : null}
                    {rule?.disabled ? (
                      <span className="resource-card-warning">
                        {t("offlineConfig.sharedDisabled")}
                      </span>
                    ) : null}
                  </div>
                  {rule ? <small>{ruleSetMeta(rule)}</small> : null}
                </div>
                <div className="local-config-ordered-group-actions">
                  {rule && onEditRuleSet ? (
                    <Tooltip title={t("localConfig.resources.groups.editRuleSet")}>
                      <Button
                        aria-label={t("localConfig.resources.groups.editRuleSet")}
                        icon={<EditOutlined />}
                        onClick={() => onEditRuleSet(rule.id)}
                        size="small"
                        type="text"
                      />
                    </Tooltip>
                  ) : null}
                  <Button
                    aria-label={t("localConfig.resources.groups.removeRuleSet")}
                    danger
                    icon={<DeleteOutlined />}
                    onClick={() =>
                      onChange({
                        ...draft,
                        ruleSetReferences: draft.ruleSetReferences.filter(
                          (_, candidate) => candidate !== index,
                        ),
                      })
                    }
                    size="small"
                    type="text"
                  />
                </div>
              </div>
            );
          })}
        </div>
      ) : (
        <small className="strategy-rule-set-empty">
          {t("localConfig.resources.groups.noRuleSets")}
        </small>
      )}
    </section>
  );
}

export function ResourceFieldLabel({
  helpBase,
  label,
  strong = false,
  required = false,
}: {
  helpBase?: string;
  label: string;
  strong?: boolean;
  required?: boolean;
}) {
  return (
    <div className="config-resource-field-label">
      {strong ? (
        <strong className={required ? "is-required" : undefined}>{label}</strong>
      ) : (
        <span className={required ? "is-required" : undefined}>{label}</span>
      )}
      {helpBase ? <FeatureHelp compact translationBase={helpBase} /> : null}
    </div>
  );
}
