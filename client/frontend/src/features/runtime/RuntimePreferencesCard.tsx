import { UndoOutlined } from "@ant-design/icons";
import { Alert, App, Button, Modal, Spin } from "antd";
import { useTranslation } from "react-i18next";

import { FeatureCard } from "../../components/layout/FeatureCard";
import { RuntimeBasicPreferences } from "./RuntimeBasicPreferences";
import { RuntimeDnsPreferences } from "./RuntimeDnsPreferences";
import type { RuntimePreferencesEditorState } from "./useRuntimePreferencesDraft";

export function RuntimePreferencesCard({
  preferences,
}: {
  preferences: RuntimePreferencesEditorState;
}) {
  const { t } = useTranslation();
  const { message } = App.useApp();
  const { clearError, draft, errorKey, loading, restoreState, updateDraft } =
    preferences;
  const restoring = restoreState === "saving";

  return (
    <FeatureCard
      className="runtime-preferences-card"
      headerAction={
        <Button
          disabled={!preferences.canRestore || restoreState !== "closed"}
          icon={<UndoOutlined aria-hidden />}
          onClick={preferences.requestRestore}
          size="small"
        >
          {t("home.runtimePreferences.restore.button")}
        </Button>
      }
      helpTopic="runtimePreferences"
      title={t("home.runtimePreferences.title")}
    >
      {errorKey ? (
        <Alert
          closable
          description={t(errorKey)}
          onClose={clearError}
          showIcon
          type="error"
        />
      ) : null}

      {loading ? (
        <div className="runtime-preferences-loading">
          <Spin size="small" />
          <span>{t("home.runtimePreferences.loading")}</span>
        </div>
      ) : draft ? (
        <div className="runtime-preferences-sections" key={preferences.editorKey}>
          <RuntimeBasicPreferences draft={draft} updateDraft={updateDraft} />
          <RuntimeDnsPreferences draft={draft} updateDraft={updateDraft} />
        </div>
      ) : null}

      <Modal
        centered
        cancelButtonProps={{ disabled: restoring }}
        cancelText={t("common.cancel")}
        closable={!restoring}
        confirmLoading={restoring}
        keyboard={!restoring}
        mask={{ closable: false }}
        okButtonProps={{ danger: true, disabled: !preferences.canRestore }}
        okText={t("home.runtimePreferences.restore.confirm")}
        onCancel={preferences.cancelRestore}
        onOk={async () => {
          if (await preferences.confirmRestore()) {
            void message.success(t("home.runtimePreferences.restore.saved"));
          }
        }}
        open={restoreState !== "closed"}
        title={t("home.runtimePreferences.restore.title")}
      >
        <p>{t("home.runtimePreferences.restore.scope")}</p>
        <p>{t("home.runtimePreferences.restore.impact")}</p>
        {restoreState === "failed" ? (
          <Alert
            description={t("home.runtimePreferences.restore.failed")}
            showIcon
            type="error"
          />
        ) : null}
      </Modal>
    </FeatureCard>
  );
}
