import { useEffect, useMemo, useState } from "react";
import {
  DeleteOutlined,
  EditOutlined,
  FileTextOutlined,
  GlobalOutlined,
  LinkOutlined,
  MoreOutlined,
  PlusOutlined,
  ShareAltOutlined,
} from "@ant-design/icons";
import {
  App,
  Button,
  Card,
  Checkbox,
  Dropdown,
  Empty,
  Tooltip,
} from "antd";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router-dom";
import { FlagText } from "../../../components/common/FlagText";
import { FeatureHelp } from "../../../components/help/FeatureHelp";
import {
  deleteLocalConfigResources,
  getLocalConfigResources,
  saveRuleSet,
  saveStrategyGroup,
} from "../../../services/appBridge";
import type {
  LocalConfigResourceState,
  RuleSetResource,
  StrategyGroupResource,
} from "../../../types/localConfig";
import {
  policyLabel,
  strategyGroupDisplayName,
} from "../resourceModel";
import {
  ALL_RESOURCES,
  defaultResourceFilters,
  filterResources,
  resourceConfigurations,
  resourceDeletionPreview,
  resourceOwners,
  type ResourceKind,
  type ResourceFilters,
} from "../resourceLibrary";
import {
  resourceDisplayName,
  resourcePresentation,
} from "../resourcePresentation";
import { ResourceActivationControl } from "./ResourceActivationControl";
import { ResourceLibraryToolbar } from "./ResourceLibraryToolbar";

interface ResourcePanelProps {
  state: LocalConfigResourceState;
  onChange: (state: LocalConfigResourceState) => void;
  onError: () => void;
}

export function StrategyGroupLibraryPanel(props: ResourcePanelProps) {
  return <ResourceLibraryPanel {...props} kind="groups" />;
}
export function RuleSetLibraryPanel(props: ResourcePanelProps) {
  return <ResourceLibraryPanel {...props} kind="rules" />;
}

function ResourceLibraryPanel({
  state,
  onChange,
  onError,
  kind,
}: ResourcePanelProps & { kind: ResourceKind }) {
  const { t } = useTranslation();
  const { modal, message } = App.useApp();
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [filters, setFilters] = useState(defaultResourceFilters);
  const [selecting, setSelecting] = useState(false);
  const [selected, setSelected] = useState<string[]>([]);
  const items = kind === "groups" ? state.strategyGroups : state.ruleSets;
  const visible = useMemo(
    () =>
      filterResources<StrategyGroupResource | RuleSetResource>(
        items,
        state,
        kind,
        filters,
      ),
    [items, state, kind, filters],
  );
  useEffect(() => setSelected([]), [state.revision, state.configReferences]);
  const changeFilter = (next: ResourceFilters) => {
    setFilters(next);
    setSelected([]);
  };
  const changeState = (next: LocalConfigResourceState) =>
    onChange({
      ...next,
      platform: state.platform,
      configReferences: next.configReferences ?? state.configReferences,
    });
  const reload = async () => {
    setBusy(true);
    try {
      onChange(await getLocalConfigResources());
      setSelected([]);
    } catch {
      onError();
    } finally {
      setBusy(false);
    }
  };
  const toggle = async (
    item: StrategyGroupResource | RuleSetResource,
    enabled: boolean,
  ) => {
    setBusy(true);
    try {
      changeState(
        kind === "groups"
          ? await saveStrategyGroup({
              ...(item as StrategyGroupResource),
              disabled: !enabled,
            })
          : await saveRuleSet({
              ...(item as RuleSetResource),
              disabled: !enabled,
            }),
      );
    } catch {
      onError();
    } finally {
      setBusy(false);
    }
  };
  const confirmDelete = (ids: string[]) => {
    const preview = resourceDeletionPreview(state, kind, ids);
    const eligibleIds = preview.deletable.map((item) => item.id);
    modal.confirm({
      title: t("resourceLibrary.deleteTitle"),
      content: (
        <div className="resource-delete-preview">
          {preview.deletable.length ? (
            <>
              <p>
                {t("resourceLibrary.deletable", {
                  count: preview.deletable.length,
                })}
              </p>
              <ul>
                {preview.deletable.map((item) => (
                  <li key={item.id}>
                    <FlagText>{item.name}</FlagText>
                  </li>
                ))}
              </ul>
            </>
          ) : null}
          {preview.blocked.length ? (
            <>
              <p>
                {t("resourceLibrary.blocked", {
                  count: preview.blocked.length,
                })}
              </p>
              <ul>
                {preview.blocked.map(({ item, parents }) => (
                  <li key={item.id}>
                    <FlagText>{item.name}</FlagText>
                    <span className="resource-delete-parent">
                      {" "}
                      →{" "}
                      <FlagText>
                        {parents.map((parent) => parent.name).join("、")}
                      </FlagText>
                    </span>
                  </li>
                ))}
              </ul>
            </>
          ) : null}
          <p>{t("resourceLibrary.deleteNote")}</p>
        </div>
      ),
      okText: t("resourceLibrary.deleteCount", { count: eligibleIds.length }),
      cancelText: t("common.cancel"),
      okButtonProps: { danger: true, disabled: !eligibleIds.length },
      onOk: async () => {
        setBusy(true);
        try {
          onChange(
            await deleteLocalConfigResources({
              kind,
              ids: eligibleIds,
              expectedRevision: state.revision,
            }),
          );
          setSelected([]);
        } catch {
          void message.error(t("resourceLibrary.deleteFailed"));
          throw new Error("resource deletion rejected");
        } finally {
          setBusy(false);
        }
      },
    });
  };
  const createButton = (
    <Button
      disabled={busy}
      icon={<PlusOutlined />}
      type="primary"
      onClick={
        kind === "rules" ? () => navigate("/config/rule-sets/new") : undefined
      }
    >
      {t(
        kind === "groups"
          ? "localConfig.resources.groups.create"
          : "localConfig.resources.ruleSets.create",
      )}
    </Button>
  );
  const create = (
    <div className="resource-library-create">
      {kind === "groups" ? (
        <Dropdown
          trigger={["click"]}
          menu={{
            items: ["rule", "selector"].map((value) => ({
              key: value,
              label: t(`localConfig.resources.groups.kinds.${value}`),
            })),
            onClick: ({ key }) => navigate(`/config/groups/new/${key}`),
          }}
        >
          {createButton}
        </Dropdown>
      ) : (
        createButton
      )}
      <FeatureHelp
        compact
        translationBase={
          kind === "groups"
            ? "localConfig.fieldHelp.local-strategy-groups"
            : "localConfig.fieldHelp.local-rule-sets"
        }
      />
    </div>
  );
  return (
    <div className="config-resource-panel">
      <ResourceLibraryToolbar
        kind={kind}
        state={state}
        filters={filters}
        onFilter={changeFilter}
        busy={busy}
        shown={visible.length}
        total={items.length}
        selected={selected.length}
        selecting={selecting}
        onSelecting={() => {
          setSelecting(!selecting);
          setSelected([]);
        }}
        onSelectAll={(checked) =>
          setSelected(checked ? visible.map((item) => item.id) : [])
        }
        onClear={() => setSelected([])}
        onDelete={() => confirmDelete(selected)}
        onReload={() => {
          void reload();
        }}
        create={create}
      />
      <div className="config-resource-card-grid">
        {visible.map((item) => {
          const presentation = resourcePresentation(item);
          const group =
            kind === "groups" ? (item as StrategyGroupResource) : null;
          const rule = kind === "rules" ? (item as RuleSetResource) : null;
          const fullName = group
            ? strategyGroupDisplayName(group)
            : resourceDisplayName(item);
          const wrongPlatform =
            rule?.platform &&
            state.platform &&
            rule.platform !== state.platform;
          const owners = rule ? resourceOwners(state, rule.id) : [];
          const configs = group
            ? resourceConfigurations(state, "groups", group.id)
            : [];
          const parentDisabled = owners.some((parent) => parent.disabled);
          const checked = selected.includes(item.id);
          const editRoute = `/config/${kind === "groups" ? "groups" : "rule-sets"}/${item.id}/edit`;

          const tone = group
            ? group.kind === "selector"
              ? "selector"
              : group.policy.mode === "direct"
                ? "direct"
                : group.policy.mode === "reject"
                  ? "reject"
                  : "proxy"
            : rule?.sourceType === "http"
              ? "http"
              : "inline";

          const badgeText = group
            ? group.kind === "selector"
              ? t("localConfig.resources.groups.kinds.selector")
              : policyLabel(group, t)
            : rule
              ? t(`resourceLibrary.sourceShort.${rule.sourceType}`)
              : "";

          const metaParts: string[] = [];
          if (group) {
            if (group.kind === "selector") {
              metaParts.push(group.type || "select");
              if (group.autoSelect) metaParts.push("Auto");
            } else {
              metaParts.push(t("localConfig.resources.groups.kinds.rule"));
            }
            metaParts.push(
              group.ruleOutput === "inline" ? "inline" : "RULE-SET",
            );
            metaParts.push(
              t("localConfig.resources.groups.ruleSetCount", {
                count: group.ruleSetReferences.length,
              }),
            );
          } else if (rule) {
            metaParts.push(t(`resourceLibrary.behaviorShort.${rule.behavior}`));
            metaParts.push(
              rule.sourceType === "inline"
                ? t("resourceLibrary.ruleItemsCount", {
                    count: rule.payload.length,
                  })
                : rule.format.toUpperCase(),
            );
            if (rule.platform) {
              metaParts.push(t(`offlineConfig.platforms.${rule.platform}`));
            }
            if (rule.noResolve) {
              metaParts.push("no-resolve");
            }
          }

          const relationText = group
            ? configs.length === 0
              ? t("resourceLibrary.unlinkedConfig")
              : configs.length === 1
                ? t("resourceLibrary.usedBy", { name: configs[0].name })
                : t("resourceLibrary.usedByMore", {
                    name: configs[0].name,
                    more: configs.length - 1,
                  })
            : owners.length === 0
              ? t("resourceLibrary.unlinkedGroup")
              : t("resourceLibrary.ownerGroup", {
                  name: strategyGroupDisplayName(owners[0]),
                });
          const relationTooltip = group
            ? configs.map((entry) => entry.name).join(" · ")
            : owners.map((entry) => strategyGroupDisplayName(entry)).join(" · ");
          const hasRelation = group ? configs.length > 0 : owners.length > 0;

          const activateCard = () => {
            if (busy) return;
            if (selecting) {
              setSelected(
                checked
                  ? selected.filter((id) => id !== item.id)
                  : [...selected, item.id],
              );
            } else {
              navigate(editRoute);
            }
          };

          return (
            <Card
              key={item.id}
              variant="borderless"
              data-tone={tone}
              className={`config-resource-card resource-library-card is-clickable${checked ? " is-selected" : ""}${item.disabled ? " is-disabled" : ""}`}
              onClick={(event) => {
                const target = event.target as HTMLElement;
                if (
                  target.closest(
                    "button, a, input, [role='switch'], [role='checkbox'], [role='menuitem'], .ant-dropdown",
                  )
                ) {
                  return;
                }
                activateCard();
              }}
              onKeyDown={(event) => {
                if (
                  event.target === event.currentTarget &&
                  !busy &&
                  (event.key === "Enter" || event.key === " ")
                ) {
                  event.preventDefault();
                  activateCard();
                }
              }}
              role="button"
              tabIndex={busy ? -1 : 0}
            >
              <div className="config-resource-card-heading">
                {selecting ? (
                  <span onClick={(event) => event.stopPropagation()}>
                    <Checkbox
                      disabled={busy}
                      aria-label={t("resourceLibrary.selectItem", {
                        name: fullName,
                      })}
                      checked={checked}
                      onChange={(event) =>
                        setSelected(
                          event.target.checked
                            ? [...selected, item.id]
                            : selected.filter((id) => id !== item.id),
                        )
                      }
                    />
                  </span>
                ) : null}
                <span className="config-resource-card-icon" aria-hidden="true">
                  {presentation.emoji ? (
                    <FlagText>{presentation.emoji}</FlagText>
                  ) : group ? (
                    group.kind === "selector" ? (
                      <ShareAltOutlined />
                    ) : (
                      <FileTextOutlined />
                    )
                  ) : (
                    <GlobalOutlined />
                  )}
                </span>
                <Tooltip title={<FlagText>{fullName}</FlagText>}>
                  <strong className="resource-library-card-title">
                    <FlagText>{presentation.displayName}</FlagText>
                  </strong>
                </Tooltip>
                <span className={`resource-kind-badge tone-${tone}`}>
                  {badgeText}
                </span>
                <span onClick={(event) => event.stopPropagation()}>
                  <Dropdown
                    trigger={["click"]}
                    menu={{
                      items: [
                        {
                          key: "edit",
                          icon: <EditOutlined />,
                          label: t("common.edit"),
                        },
                        {
                          key: "delete",
                          danger: true,
                          icon: <DeleteOutlined />,
                          label: t("common.delete"),
                        },
                      ],
                      onClick: ({ key }) => {
                        if (key === "edit") navigate(editRoute);
                        if (key === "delete") confirmDelete([item.id]);
                      },
                    }}
                    disabled={busy}
                  >
                    <Button
                      aria-label={t("localConfig.resources.actions", {
                        name: fullName,
                      })}
                      icon={<MoreOutlined />}
                      type="text"
                      disabled={busy}
                    />
                  </Dropdown>
                </span>
              </div>

              <div className="resource-card-meta" title={metaParts.join(" · ")}>
                {metaParts.join(" · ")}
              </div>

              <div className="config-resource-card-footer">
                <div className="resource-card-relation-wrap">
                  <Tooltip
                    title={
                      relationTooltip ? (
                        <FlagText>{relationTooltip}</FlagText>
                      ) : undefined
                    }
                  >
                    <span
                      className={`resource-card-relation${hasRelation ? " is-linked" : ""}`}
                    >
                      {hasRelation ? <LinkOutlined /> : null}
                      <span>
                        <FlagText>{relationText}</FlagText>
                      </span>
                    </span>
                  </Tooltip>
                  {wrongPlatform ? (
                    <span className="resource-card-warning">
                      {t("resourceLibrary.notApplicable")}
                    </span>
                  ) : parentDisabled ? (
                    <span className="resource-card-warning">
                      {t("resourceLibrary.parentDisabled")}
                    </span>
                  ) : null}
                </div>
                <ResourceActivationControl
                  name={fullName}
                  disabled={item.disabled}
                  busy={busy}
                  onChange={(enabled) => {
                    void toggle(item, enabled);
                  }}
                />
              </div>
            </Card>
          );
        })}
      </div>
      {!visible.length ? (
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={t("resourceLibrary.empty")}
        >
          {items.length > 0 &&
          (filters.query.trim() !== "" ||
            filters.config !== ALL_RESOURCES ||
            filters.kind !== ALL_RESOURCES ||
            filters.groups.length > 0) ? (
            <Button
              onClick={() => changeFilter(defaultResourceFilters())}
              size="small"
            >
              {t("common.clearFilters")}
            </Button>
          ) : null}
        </Empty>
      ) : null}
    </div>
  );
}
