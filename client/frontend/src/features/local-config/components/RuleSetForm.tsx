import { EmojiPickerField } from "../../../components/common/EmojiPicker";
import { FlagText } from "../../../components/common/FlagText";
import { resourceOwners } from "../resourceLibrary";
import { strategyGroupDisplayName } from "../resourceModel";
import { resourcePresentation } from "../resourcePresentation";
import { EditOutlined, LinkOutlined } from "@ant-design/icons";
import { Button, Card, Input, InputNumber, Select, Switch, Tooltip } from "antd";
import { useTranslation } from "react-i18next";
import type {
  LocalConfigResourceState,
  RuleSetResource,
} from "../../../types/localConfig";
import { ResourceFieldLabel } from "./StrategyRuleSetReferencesEditor";
import { RuleDocumentationButton } from "../../../components/help/RuleDocumentationButton";
import { RulePayloadEditor } from "./RulePayloadEditor";

export function RuleSetForm({
  draft,
  setDraft,
  state,
  onEditGroup,
}: {
  draft: RuleSetResource;
  setDraft: (value: RuleSetResource) => void;
  state: LocalConfigResourceState;
  onEditGroup?: (id: string) => void;
}) {
  const { t } = useTranslation();
  const owners = draft.id ? resourceOwners(state, draft.id) : [];
  return (
    <div className="rule-set-page-grid config-resource-form">
      <Card className="feature-card" variant="borderless">
        <div className="config-resource-form">
          <div className="resource-name-icon-row">
            <EmojiPickerField
              value={resourcePresentation(draft).emoji}
              onChange={(emoji) =>
                setDraft({
                  ...draft,
                  emoji,
                  name: resourcePresentation(draft).displayName,
                })
              }
            />
            <label>
              <span className="is-required">{t("localConfig.resources.name")}</span>
              <Input
                maxLength={80}
                value={draft.name}
                onChange={(event) =>
                  setDraft({ ...draft, name: event.target.value })
                }
              />
            </label>
          </div>
          <label>
            <span>{t("localConfig.resources.ruleSets.sourceType")}</span>
            <Select
              value={draft.sourceType}
              onChange={(sourceType) =>
                setDraft({
                  ...draft,
                  sourceType,
                })
              }
              options={["inline", "http"].map((value) => ({
                value,
                label: t(`localConfig.resources.ruleSets.sourceTypes.${value}`),
              }))}
            />
          </label>
          <label>
            <span>{t("localConfig.resources.ruleSets.behavior")}</span>
            <Select
              value={draft.behavior}
              onChange={(behavior) =>
                setDraft({
                  ...draft,
                  behavior,
                  noResolve: behavior === "ipcidr" ? draft.noResolve : false,
                  format:
                    behavior === "classical" && draft.format === "mrs"
                      ? "yaml"
                      : draft.format,
                })
              }
              options={["classical", "domain", "ipcidr"].map((value) => ({
                value,
                label: t(`localConfig.resources.ruleSets.behaviors.${value}`),
              }))}
            />
          </label>
          {draft.sourceType === "http" ? (
            <>
              <label>
                <span>{t("localConfig.resources.ruleSets.format")}</span>
                <Select
                  value={draft.format}
                  onChange={(format) => setDraft({ ...draft, format })}
                  options={(draft.behavior === "classical"
                    ? ["yaml", "text"]
                    : ["yaml", "text", "mrs"]
                  ).map((value) => ({ value, label: value }))}
                />
              </label>
              <label>
                <span>{t("localConfig.resources.ruleSets.interval")}</span>
                <InputNumber
                  min={60}
                  value={draft.interval}
                  onChange={(interval) =>
                    setDraft({ ...draft, interval: interval ?? 86400 })
                  }
                />
              </label>
            </>
          ) : null}
          {draft.behavior === "ipcidr" ? (
            <div className="config-resource-field">
              <ResourceFieldLabel
                helpBase="localConfig.resources.ruleSets.help.noResolve"
                label={t("localConfig.resources.ruleSets.noResolve")}
              />
              <div className="config-resource-switch-control">
                <Switch
                  aria-label={t("localConfig.resources.ruleSets.noResolve")}
                  checked={draft.noResolve}
                  onChange={(noResolve) => setDraft({ ...draft, noResolve })}
                />
                <span>
                  {t(draft.noResolve ? "offlineConfig.enabled" : "offlineConfig.disabled")}
                </span>
              </div>
            </div>
          ) : null}
          <div className="config-resource-field">
            <ResourceFieldLabel
              helpBase="offlineConfig.help.platform"
              label={t("offlineConfig.platform")}
            />
            <Select<NonNullable<RuleSetResource["platform"]>>
              aria-label={t("offlineConfig.platform")}
              value={draft.platform || ""}
              onChange={(platform) => setDraft({ ...draft, platform })}
              options={["", "windows", "darwin", "linux"].map((value) => ({
                value,
                label: t(`offlineConfig.platforms.${value || "all"}`),
              }))}
            />
          </div>
          {draft.id ? (
            <div className="rule-set-owner-box">
              <span
                className={`resource-card-relation${owners.length ? " is-linked" : ""}`}
              >
                {owners.length ? <LinkOutlined /> : null}
                <span>
                  <FlagText>
                    {owners.length
                      ? t("resourceLibrary.ownerGroup", {
                          name: strategyGroupDisplayName(owners[0]),
                        })
                      : t("resourceLibrary.unlinkedGroup")}
                  </FlagText>
                </span>
              </span>
              {owners.length > 0 && onEditGroup ? (
                <Tooltip title={t("localConfig.editorResources.editGroup")}>
                  <Button
                    aria-label={t("localConfig.editorResources.editGroup")}
                    icon={<EditOutlined />}
                    onClick={() => onEditGroup(owners[0].id)}
                    size="small"
                    type="text"
                  />
                </Tooltip>
              ) : null}
            </div>
          ) : null}
        </div>
      </Card>
      <Card className="feature-card rule-set-content-card" variant="borderless">
        <div className="config-resource-form">
          <div className="rule-documentation-heading">
            <ResourceFieldLabel
              helpBase="localConfig.resources.ruleSets.help.payload"
              label={t(
                draft.sourceType === "http"
                  ? "localConfig.resources.ruleSets.url"
                  : "localConfig.resources.ruleSets.payload",
              )}
              required
            />
            <RuleDocumentationButton />
          </div>
          {draft.sourceType === "inline" ? (
            <RulePayloadEditor
              value={draft.payloadYaml}
              behavior={draft.behavior}
              onChange={(payloadYaml) => setDraft({ ...draft, payloadYaml })}
            />
          ) : (
            <Input.TextArea
              className="config-yaml-input rule-set-url-input"
              aria-label={t("localConfig.resources.ruleSets.url")}
              autoSize={{ minRows: 2, maxRows: 5 }}
              spellCheck={false}
              value={draft.url}
              placeholder="https://…"
              onChange={(event) =>
                setDraft({ ...draft, url: event.target.value })
              }
            />
          )}
        </div>
      </Card>
    </div>
  );
}
