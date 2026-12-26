import { ExclamationCircleFilled, RightOutlined, SafetyCertificateOutlined } from "@ant-design/icons";
import { Button, Modal } from "antd";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { useRuntimeStatus } from "../../app/runtime/RuntimeStatusContext";
import { checkWindowsNetwork } from "../../services/appBridge";
import type { WindowsNetworkReport } from "../../types/runtime";
import { networkRows, networkSummary } from "./windowsNetwork";

interface Props {
  generationID: string;
  report: WindowsNetworkReport;
}

export function WindowsNetworkStatus({ generationID, report }: Props) {
  const { t } = useTranslation();
  const { refresh } = useRuntimeStatus();
  const [open, setOpen] = useState(false);
  const [task, setTask] = useState<"check" | "repair" | null>(null);
  const [failed, setFailed] = useState(false);
  const summary = networkSummary(report);
  const warning = summary === "warning";
  const rows = networkRows(report);

  async function run(action: "check" | "repair") {
    if (task) return;
    setFailed(false);
    setTask(action);
    try {
      await checkWindowsNetwork(generationID, action === "repair");
      await refresh();
    } catch {
      setFailed(true);
    } finally {
      setTask(null);
    }
  }

  return (
    <>
      <button
        type="button"
        className={`runtime-health-summary status-navigation-action${warning ? " error" : ""}`}
        onClick={() => setOpen(true)}
      >
        {warning ? <ExclamationCircleFilled /> : <SafetyCertificateOutlined />}
        <span>{t(`windowsNetwork.summary.${summary}`)} · {t("windowsNetwork.open")}</span>
        <RightOutlined />
      </button>
      <Modal
        open={open}
        width={500}
        title={t("windowsNetwork.title")}
        onCancel={() => setOpen(false)}
        footer={[
          <Button key="check" disabled={task === "repair"} loading={task === "check"} onClick={() => void run("check")}>
            {t("windowsNetwork.check")}
          </Button>,
          <Button key="repair" type="primary" disabled={task === "check"} loading={task === "repair"} onClick={() => void run("repair")}>
            {t("windowsNetwork.repair")}
          </Button>,
        ]}
      >
        <div className="windows-network-report" aria-busy={Boolean(task)} aria-live="polite">
          <dl>
            {rows.map(({ key, result, warning }) => (
              <div key={key}>
                <dt>{t(`windowsNetwork.labels.${key}`)}</dt>
                <dd className={warning ? "warning" : undefined}>{t(`windowsNetwork.result.${result}`)}</dd>
              </div>
            ))}
          </dl>
          {report.retried && <p>{t("windowsNetwork.retry")}</p>}
          {rows.some(r => r.warning && (r.key === "route" || r.key === "adapter")) && <p>{t("windowsNetwork.restart")}</p>}
          <p>{t("windowsNetwork.privacy")}</p>
          <p>{t("windowsNetwork.scope")}</p>
          {failed && <p role="alert" className="warning">{t("windowsNetwork.failed")}</p>}
        </div>
      </Modal>
    </>
  );
}
