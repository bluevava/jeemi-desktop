import { FlagText } from "../../../components/common/FlagText";
import { EditOutlined } from "@ant-design/icons";
import { Button, Tooltip } from "antd";
import { useTranslation } from "react-i18next";

import type { SubscriptionSummary } from "../../../types/subscription";

export type SubscriptionAssociationKind = "script" | "config" | "chain";

interface SubscriptionAssociationsProps {
  subscription: SubscriptionSummary;
  localScriptName?: string;
  localConfigName?: string;
  chainGroupNames: Record<string, string>;
  disabled: boolean;
  pending: SubscriptionAssociationKind | null;
  onBind: (kind: SubscriptionAssociationKind) => void;
  onUnbind: (kind: SubscriptionAssociationKind) => void;
  onOpenResource?: (kind: SubscriptionAssociationKind) => void;
}

export function SubscriptionAssociations({
  subscription,
  localScriptName,
  localConfigName,
  chainGroupNames,
  disabled,
  pending,
  onBind,
  onUnbind,
  onOpenResource,
}: SubscriptionAssociationsProps) {
  const { t } = useTranslation();
  const missing = t("subscription.card.resourceUnavailable");
  const chainIDs = subscription.chainProxyGroupIds ?? [];
  const hasScript = !!subscription.localScriptId;
  const hasConfig = !!subscription.localConfigId;
  const rows: {
    kind: SubscriptionAssociationKind;
    label: string;
    bound: boolean;
    available: boolean;
    exclusiveLabel: string;
    name: string;
  }[] = [
    {
      kind: "script",
      label: t("subscription.card.handlerScript"),
      bound: hasScript,
      available: !!localScriptName,
      exclusiveLabel:
        !hasScript && hasConfig ? t("subscription.card.exclusiveWithConfig") : "",
      name: localScriptName || missing,
    },
    {
      kind: "config",
      label: t("subscription.card.handlerConfig"),
      bound: hasConfig,
      available: !!localConfigName,
      exclusiveLabel:
        !hasConfig && hasScript ? t("subscription.card.exclusiveWithScript") : "",
      name: localConfigName || missing,
    },
    {
      kind: "chain",
      label: t("subscription.card.handlerChain"),
      bound: chainIDs.length > 0,
      available: chainIDs.length > 0,
      exclusiveLabel: "",
      name: chainIDs.map((id) => chainGroupNames[id] || missing).join(" · "),
    },
  ];

  return (
    <div
      className="subscription-card-associations"
      onClick={(event) => event.stopPropagation()}
    >
      {rows.map(({ kind, label, bound, available, exclusiveLabel, name }) => (
        <div
          className={`subscription-association-row${bound ? " bound" : ""}${exclusiveLabel ? " is-exclusive" : ""}`}
          key={kind}
        >
          <span className="subscription-association-label">{label}</span>
          {bound ? (
            <Tooltip title={<FlagText>{name}</FlagText>}>
              <button
                aria-label={t("subscription.card.changeBinding", {
                  type: label,
                  name,
                })}
                className="subscription-association-name"
                disabled={disabled}
                onClick={() => onBind(kind)}
                type="button"
              >
                <FlagText>{name}</FlagText>
              </button>
            </Tooltip>
          ) : exclusiveLabel ? (
            <span className="subscription-association-exclusive">
              {exclusiveLabel}
            </span>
          ) : (
            <span className="subscription-association-space" />
          )}
          {bound && available && onOpenResource ? (
            <Tooltip
              title={t("subscription.card.openResource", { type: label, name })}
            >
              <Button
                aria-label={t("subscription.card.openResource", {
                  type: label,
                  name,
                })}
                className="subscription-association-edit"
                disabled={disabled}
                icon={<EditOutlined />}
                onClick={() => onOpenResource(kind)}
                size="small"
                type="text"
              />
            </Tooltip>
          ) : null}
          <Button
            aria-label={t(
              bound
                ? "subscription.card.unbindType"
                : "subscription.card.bindType",
              { type: label },
            )}
            className="subscription-association-action"
            disabled={disabled}
            loading={pending === kind}
            onClick={() => (bound ? onUnbind(kind) : onBind(kind))}
            size="small"
            type="text"
          >
            {t(bound ? "subscription.card.unbind" : "subscription.card.bind")}
          </Button>
        </div>
      ))}
    </div>
  );
}
