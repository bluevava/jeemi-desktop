import { flagSelectRenderers } from "../../../components/common/flagSelectRenderers";
import { FlagText } from "../../../components/common/FlagText";
import { emptyStrategyGroup, policyLabel } from "../resourceModel";
import { resourceDisplayName, resourcePresentation } from "../resourcePresentation";
import { LocalMatchControl } from "./LocalMatchControl";
import { requiresProxySelector, strategyGroupEnabled } from "../resourceActivation";
import { useState } from "react";
import {
  DeleteOutlined,
  EditOutlined,
  FileTextOutlined,
  HolderOutlined,
  LockOutlined,
  PlusOutlined,
  ShareAltOutlined,
} from "@ant-design/icons";
import { Alert, Button, Empty, Select, Switch, Tag, Tooltip } from "antd";
import { useTranslation } from "react-i18next";

import { FeatureHelp } from "../../../components/help/FeatureHelp";
import type {
  LocalConfigResourcePlan,
  LocalConfigResourceState,
  StrategyGroupResource,
} from "../../../types/localConfig";

interface LocalConfigResourcePlanEditorProps {
  resources: LocalConfigResourceState;
  value: LocalConfigResourcePlan;
  onChange: (value: LocalConfigResourcePlan) => void;
  onEditGroup?: (id: string) => void;
  onCreateGroup?: () => void;
}

export function LocalConfigRulesEditor({
  resources,
  value,
  onChange,
  onEditGroup,
  onCreateGroup,
}: LocalConfigResourcePlanEditorProps) {
  const { t } = useTranslation();
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null);
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null);
  const rulesEnabled = !value.rulesDisabled;
  const disabledGroups = new Set(value.disabledStrategyGroupIds);
  const ruleSetsById = new Map(resources.ruleSets.map((item) => [item.id, item]));
  const selectedGroups = value.strategyGroupIds.map((id) => {
    const found = resources.strategyGroups.find((group) => group.id === id);
    return {
      missing: !found,
      group: found ?? {
        ...emptyStrategyGroup("rule"),
        id,
        name: t("localConfig.redesign.missingGroup", { id }),
      },
    };
  });
  const selected = new Set(value.strategyGroupIds);
  const availableGroups = resources.strategyGroups.filter(
    (group) => !selected.has(group.id),
  );

  const moveGroup = (from: number, to: number) => {
    if (from === to || from < 0 || to < 0) {
      return;
    }
    const next = [...value.strategyGroupIds];
    const [moved] = next.splice(from, 1);
    next.splice(to, 0, moved);
    onChange({ ...value, strategyGroupIds: next });
  };

  return (
    <div className="config-field-editor local-config-rules-editor">
      <div className="local-config-rules-activation">
        <div className="config-resource-field-label">
          <strong>{t("localConfig.editorResources.rulesEnabled")}</strong>
          <FeatureHelp
            compact
            translationBase="localConfig.editorResources.help.activation"
          />
        </div>
        <Switch
          aria-label={t("localConfig.editorResources.rulesEnabled")}
          checked={rulesEnabled}
          onChange={(enabled) =>
            onChange({ ...value, rulesDisabled: !enabled })
          }
        />
      </div>

      <section className="local-config-plan-step local-config-ordered-groups">
        <div className="local-config-ordered-groups-heading">
          <div className="local-config-plan-step-title">
            <span className="local-config-step-index">1</span>
            <strong>{t("localConfig.editorResources.stepGroups")}</strong>
          </div>
          <div className="local-config-ordered-groups-controls">
            <Select<string>
              {...flagSelectRenderers}
              showSearch
              optionFilterProp="label"
              disabled={!rulesEnabled || availableGroups.length === 0}
              onSelect={(id) =>
                onChange({
                  ...value,
                  strategyGroupIds: [...value.strategyGroupIds, id],
                })
              }
              options={availableGroups.map((group) => ({
                value: group.id,
                label: `${strategyGroupDisplayName(group)} · ${
                  group.kind === "selector"
                    ? t("localConfig.resources.groups.kinds.selector")
                    : `${t("localConfig.resources.groups.kinds.rule")}（${policyLabel(group, t)}）`
                }`,
              }))}
              placeholder={
                resources.strategyGroups.length > 0
                  ? t("localConfig.editorResources.addGroup")
                  : t("localConfig.editorResources.groupsEmpty")
              }
              suffixIcon={<PlusOutlined />}
              value={undefined}
            />
            {resources.strategyGroups.length === 0 && onCreateGroup ? (
              <Button icon={<PlusOutlined />} onClick={onCreateGroup}>
                {t("localConfig.editorResources.createGroupShortcut")}
              </Button>
            ) : null}
          </div>
        </div>
        {selectedGroups.length > 0 ? (
          <div className="local-config-ordered-group-list">
            {selectedGroups.map(({ group, missing }, index) => {
              const presentation = resourcePresentation(group);
              const enabled = strategyGroupEnabled(value, group);
              const tone =
                group.kind === "selector"
                  ? "selector"
                  : group.policy.mode === "direct"
                    ? "direct"
                    : group.policy.mode === "reject"
                      ? "reject"
                      : "proxy";
              const badgeText =
                group.kind === "selector"
                  ? t("localConfig.resources.groups.kinds.selector")
                  : policyLabel(group, t);
              const ruleSetNames = group.ruleSetReferences
                .map((ref) => ruleSetsById.get(ref.ruleSetId))
                .filter((item): item is NonNullable<typeof item> => Boolean(item))
                .map((item) => resourceDisplayName(item));
              const ruleSetPreview =
                ruleSetNames.length > 0
                  ? t("localConfig.editorResources.groupRuleSetsPreview", {
                      names:
                        ruleSetNames.length <= 3
                          ? ruleSetNames.join("、")
                          : `${ruleSetNames.slice(0, 3).join("、")} +${ruleSetNames.length - 3}`,
                    })
                  : t("localConfig.resources.groups.ruleSetCount", {
                      count: group.ruleSetReferences.length,
                    });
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
                  className={`local-config-ordered-group-row${!enabled ? " is-disabled" : ""}${draggedIndex === index ? " is-dragging" : ""}${dropPosition}`}
                  draggable={rulesEnabled}
                  key={group.id}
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
                    if (rulesEnabled && draggedIndex !== null) {
                      moveGroup(draggedIndex, index);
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
                    ) : group.kind === "selector" ? (
                      <ShareAltOutlined />
                    ) : (
                      <FileTextOutlined />
                    )}
                  </span>
                  <div className="local-config-ordered-group-copy">
                    <div className="local-config-ordered-group-title">
                      <strong>
                        <FlagText>{presentation.displayName}</FlagText>
                      </strong>
                      {!missing ? (
                        <span className={`resource-kind-badge tone-${tone}`}>
                          {badgeText}
                        </span>
                      ) : null}
                      {group.disabled ? (
                        <span className="resource-card-warning">
                          {t("offlineConfig.sharedDisabled")}
                        </span>
                      ) : null}
                    </div>
                    <small title={ruleSetNames.join("、")}>
                      <FlagText>{ruleSetPreview}</FlagText>
                      {" · "}
                      {group.ruleOutput === "inline" ? "inline" : "RULE-SET"}
                    </small>
                  </div>
                  <div className="local-config-ordered-group-actions">
                    <Tooltip
                      title={t("localConfig.editorResources.groupEnabled", {
                        name: strategyGroupDisplayName(group),
                      })}
                    >
                      <Switch
                        aria-label={t("localConfig.editorResources.groupEnabled", {
                          name: strategyGroupDisplayName(group),
                        })}
                        checked={!group.disabled && !disabledGroups.has(group.id)}
                        disabled={!rulesEnabled || group.disabled}
                        size="small"
                        onChange={(nextEnabled) =>
                          onChange({
                            ...value,
                            disabledStrategyGroupIds: nextEnabled
                              ? value.disabledStrategyGroupIds.filter(
                                  (id) => id !== group.id,
                                )
                              : [...value.disabledStrategyGroupIds, group.id],
                          })
                        }
                      />
                    </Tooltip>
                    {!missing && onEditGroup ? (
                      <Tooltip title={t("localConfig.editorResources.editGroup")}>
                        <Button
                          aria-label={t("localConfig.editorResources.editGroup")}
                          icon={<EditOutlined />}
                          onClick={() => onEditGroup(group.id)}
                          size="small"
                          type="text"
                        />
                      </Tooltip>
                    ) : null}
                    <Button
                      aria-label={t("localConfig.editorResources.removeGroup")}
                      danger
                      disabled={!rulesEnabled}
                      icon={<DeleteOutlined />}
                      onClick={() =>
                        onChange({
                          ...value,
                          strategyGroupIds: value.strategyGroupIds.filter(
                            (id) => id !== group.id,
                          ),
                          disabledStrategyGroupIds:
                            value.disabledStrategyGroupIds.filter(
                              (id) => id !== group.id,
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
          <Empty
            description={t("localConfig.editorResources.noGroups")}
            image={Empty.PRESENTED_IMAGE_SIMPLE}
          />
        )}
      </section>

      <section className="local-config-plan-step">
        <div className="local-config-plan-step-title">
          <span className="local-config-step-index">2</span>
          <strong>{t("localConfig.editorResources.stepRouting")}</strong>
        </div>
        <div className="local-config-rule-plan-modes">
          <label>
            <div className="config-resource-field-label">
              <span>{t("localConfig.editorResources.ruleStrategy")}</span>
            </div>
            <Select
              {...flagSelectRenderers}
              aria-label={t("localConfig.editorResources.ruleStrategy")}
              disabled={!rulesEnabled}
              onSelect={(ruleStrategy) => onChange({ ...value, ruleStrategy })}
              options={[
                {
                  value: "prepend",
                  label: t("localConfig.editorResources.rulesPrepend"),
                },
                {
                  value: "append_before_terminal",
                  label: t("localConfig.editorResources.rulesBeforeTerminal"),
                },
                {
                  value: "replace",
                  label: t("localConfig.editorResources.rulesRebuild"),
                },
              ]}
              value={value.ruleStrategy}
            />
          </label>
          <LocalMatchControl
            resources={resources}
            value={value}
            onChange={onChange}
          />
        </div>
        {rulesEnabled &&
          value.ruleStrategy === "replace" &&
          !selectedGroups.some(
            ({ group }) =>
              group.kind === "selector" && strategyGroupEnabled(value, group),
          ) && (
            <Alert
              showIcon
              type="warning"
              title={t("localConfig.editorResources.rebuildSelectorRequired")}
            />
          )}
        <DefaultProxySelector
          resources={resources}
          value={value}
          onChange={onChange}
        />
      </section>
    </div>
  );
}

export function LocalConfigMatchEditor() {
  const { t } = useTranslation();
  return (
    <div className="config-field-editor">
      <div className="config-field-title-line">
        <code>rules.MATCH</code>
        <Tag icon={<LockOutlined />}>{t("localConfig.editor.locked")}</Tag>
        <FeatureHelp
          compact
          translationBase="localConfig.editorResources.help.localMatch"
        />
      </div>
      <Alert
        showIcon
        type="info"
        title={t("localConfig.editorResources.matchLocked")}
      />
    </div>
  );
}

function DefaultProxySelector({
  resources,
  value,
  onChange,
}: LocalConfigResourcePlanEditorProps) {
  const { t } = useTranslation();
  const selectors = resources.strategyGroups.filter(
    (group) => group.kind === "selector",
  );
  const required = requiresProxySelector(value, resources);
  const unavailable =
    !value.rulesDisabled &&
    required &&
    !selectors.some((group) => group.id === value.defaultProxySelectorId && strategyGroupEnabled(value, group));
  if (!required) return null;
  return (
    <div className="config-resource-field">
      <div className="config-resource-field-label">
        <span>{t("localConfig.editorResources.proxySelector")}</span>
        <FeatureHelp
          compact
          translationBase="localConfig.editorResources.help.proxySelector"
        />
      </div>
      <Select
        {...flagSelectRenderers}
        allowClear
        aria-label={t("localConfig.editorResources.proxySelector")}
        disabled={value.rulesDisabled}
        onChange={(id) =>
          onChange({ ...value, defaultProxySelectorId: id ?? "" })
        }
        options={selectors.map((selector) => ({
          value: selector.id,
          label: strategyGroupDisplayName(selector),
          disabled: !strategyGroupEnabled(value, selector),
        }))}
        placeholder={t("localConfig.editorResources.proxySelectorPlaceholder")}
        status={unavailable ? "error" : undefined}
        value={value.defaultProxySelectorId || undefined}
      />
      {unavailable && (
        <Alert
          showIcon
          type="warning"
          title={t("localConfig.editorResources.proxySelectorRequired")}
        />
      )}
    </div>
  );
}

function strategyGroupDisplayName(group: StrategyGroupResource): string {
  return group.emoji
    ? `${group.emoji} ${group.name.trim()}`
    : group.name.trim();
}
