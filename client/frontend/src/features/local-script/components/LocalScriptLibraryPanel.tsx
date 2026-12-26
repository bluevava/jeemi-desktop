import { FlagText } from "../../../components/common/FlagText";
import {
  CodeOutlined,
  DeleteOutlined,
  EditOutlined,
  ExportOutlined,
  ImportOutlined,
  MoreOutlined,
  ReloadOutlined,
} from "@ant-design/icons";
import { App, Button, Card, Dropdown, Tooltip } from "antd";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router-dom";

import { FeatureHelp } from "../../../components/help/FeatureHelp";
import { LibraryCreateCard } from "../../../components/layout/LibraryCreateCard";
import { deleteLocalScript, refreshLocalScript } from "../../../services/appBridge";
import type {
  LocalScriptState,
  LocalScriptSummary,
} from "../../../types/localScript";

interface LocalScriptLibraryPanelProps {
  busyID: string | null;
  onBusyChange: (id: string | null) => void;
  onError: (error: unknown) => void;
  onStateChange: (state: LocalScriptState) => void;
  onExport: (id: string) => void;
  onImport: (id: string) => void;
  state: LocalScriptState;
}

export function LocalScriptLibraryPanel({
  busyID,
  onBusyChange,
  onError,
  onStateChange,
  onExport,
  onImport,
  state,
}: LocalScriptLibraryPanelProps) {
  const { t, i18n } = useTranslation();
  const { modal, message } = App.useApp();
  const navigate = useNavigate();
  const [refreshingID, setRefreshingID] = useState("");
  const refreshing = useRef(false);

  const refresh = async (script: LocalScriptSummary) => {
    if (busyID !== null || refreshing.current || script.sourceType !== "url") return;
    refreshing.current = true;
    setRefreshingID(script.id);
    onBusyChange(script.id);
    try {
      onStateChange(await refreshLocalScript(script.id));
      void message.success(t("localScript.list.redownloaded"));
    } catch (error) {
      onError(error);
    } finally {
      refreshing.current = false;
      setRefreshingID("");
      onBusyChange(null);
    }
  };

  const confirmDelete = (script: LocalScriptSummary) => {
    modal.confirm({
      title: t("localScript.list.deleteTitle"),
      content: t("localScript.list.deleteDescription", { name: script.name }),
      okText: t("localScript.list.delete"),
      cancelText: t("common.cancel"),
      okButtonProps: { danger: true },
      onOk: async () => {
        onBusyChange(script.id);
        try {
          onStateChange(await deleteLocalScript(script.id));
        } catch (error) {
          onError(error);
          throw error;
        } finally {
          onBusyChange(null);
        }
      },
    });
  };

  return (
    <div className="local-config-card-grid local-script-card-grid">
      {state.scripts.map((script) => (
        <Card
          className="local-config-card local-script-card is-clickable"
          key={script.id}
          loading={busyID === script.id && refreshingID !== script.id}
          aria-busy={busyID === script.id}
          onClick={(event) => {
            const target = event.target as HTMLElement;
            if (
              busyID !== null ||
              target.closest(
                "button, a, input, [role='switch'], [role='checkbox'], [role='menuitem'], .ant-dropdown",
              )
            ) {
              return;
            }
            navigate(`/config/scripts/${script.id}/edit`);
          }}
          onKeyDown={(event) => {
            if (
              event.target === event.currentTarget &&
              busyID === null &&
              (event.key === "Enter" || event.key === " ")
            ) {
              event.preventDefault();
              navigate(`/config/scripts/${script.id}/edit`);
            }
          }}
          role="button"
          tabIndex={busyID === null ? 0 : -1}
          variant="borderless"
        >
          <div className="local-config-card-heading">
            <div className="local-config-card-identity">
              <span className="local-config-card-icon">
                <CodeOutlined />
              </span>
              <span className="local-config-card-copy">
                <strong title={script.name}><FlagText>{script.name}</FlagText></strong>
                <small title={script.description}>
                  {script.description || t("localScript.list.noDescription")}
                </small>
              </span>
            </div>
            <div
              className="local-script-card-actions"
              onClick={(event) => event.stopPropagation()}
            >
              {script.sourceType === "url" ? (
                <Tooltip title={t("localScript.list.redownload")}>
                  <Button
                    aria-label={t("localScript.list.redownloadNamed", { name: script.name })}
                    disabled={busyID !== null}
                    icon={<ReloadOutlined />}
                    loading={refreshingID === script.id}
                    onClick={() => void refresh(script)}
                    type="text"
                  />
                </Tooltip>
              ) : null}
              <Dropdown
                disabled={busyID !== null}
                menu={{
                  items: [
                    ...(script.sourceType === "url" ? [{
                      key: "redownload",
                      icon: <ReloadOutlined />,
                      label: t("localScript.list.redownload"),
                    }] : []),
                    {
                      key: "edit",
                      icon: <EditOutlined />,
                      label: t("localScript.list.edit"),
                    },
                    {
                      key: "export",
                      icon: <ExportOutlined />,
                      label: t("localPackage.export"),
                    },
                    {
                      key: "import",
                      icon: <ImportOutlined />,
                      label: t("localPackage.import"),
                    },
                    {
                      key: "delete",
                      danger: true,
                      icon: <DeleteOutlined />,
                      label: t("localScript.list.delete"),
                    },
                  ],
                  onClick: ({ key }) => {
                    if (key === "redownload") {
                      void refresh(script);
                    } else if (key === "edit") {
                      navigate(`/config/scripts/${script.id}/edit`);
                    } else if (key === "delete") {
                      confirmDelete(script);
                    } else if (key === "export") {
                      onExport(script.id);
                    } else if (key === "import") {
                      onImport(script.id);
                    }
                  },
                }}
                trigger={["click"]}
              >
                <Button
                  aria-label={t("localScript.list.menu", { name: script.name })}
                  disabled={busyID !== null}
                  icon={<MoreOutlined />}
                  type="text"
                />
              </Dropdown>
            </div>
          </div>
          <div className="local-config-card-meta-line">
            <span>
              <strong>{script.lineCount}</strong> {t("localScript.list.lines")} ·{" "}
              <strong>{formatSize(script.sizeBytes, i18n.language)}</strong>
            </span>
          </div>
          <time dateTime={script.updatedAt}>
            {t("localScript.list.updatedAt")}
            {" · "}
            {new Intl.DateTimeFormat(i18n.language, {
              dateStyle: "short",
              timeStyle: "short",
            }).format(new Date(script.updatedAt))}
          </time>
        </Card>
      ))}
      <LibraryCreateCard
        className="local-config-create-card"
        help={<FeatureHelp compact topic="localScript" />}
        onCreate={() => navigate("/config/scripts/new")}
        title={t("localScript.list.create")}
      />
    </div>
  );
}

function formatSize(bytes: number, locale: string): string {
  if (bytes < 1024) return `${bytes} B`;
  return `${new Intl.NumberFormat(locale, {
    maximumFractionDigits: 1,
  }).format(bytes / 1024)} KiB`;
}
