import { PlusOutlined } from "@ant-design/icons";
import { Button } from "antd";
import { useTranslation } from "react-i18next";
import { FeatureHelp } from "../../../components/help/FeatureHelp";

export function LocalConfigPresets({
  busy,
  onCreate,
}: {
  busy: string | null;
  onCreate: (kind: "general" | "process") => void;
}) {
  const { t } = useTranslation();
  return (
    <section className="local-config-presets-bar">
      <div className="local-config-presets-header">
        <span className="local-config-presets-title">
          <strong>{t("resourceLibrary.presetsTitle")}</strong>
          <FeatureHelp compact translationBase="offlineConfig.help.presets" />
        </span>
      </div>
      <div className="local-config-presets-grid">
        {(["general", "process"] as const).map((kind) => {
          const description = t(`offlineConfig.${kind}Description`);
          return (
            <div className="local-config-preset-item" key={kind}>
              <div className="local-config-preset-copy">
                <strong>{t(`offlineConfig.${kind}`)}</strong>
                <p title={description}>{description}</p>
              </div>
              <Button
                disabled={busy !== null}
                icon={<PlusOutlined />}
                loading={busy === `preset:${kind}`}
                onClick={() => onCreate(kind)}
                size="small"
              >
                {t("offlineConfig.create")}
              </Button>
            </div>
          );
        })}
      </div>
    </section>
  );
}
