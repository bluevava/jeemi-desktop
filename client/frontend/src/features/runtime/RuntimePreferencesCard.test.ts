import type { ButtonProps, ModalProps } from "antd";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, expect, it, vi } from "vitest";

import { RuntimePreferencesCard } from "./RuntimePreferencesCard";
import type { RuntimePreferencesEditorState } from "./useRuntimePreferencesDraft";

const controls = vi.hoisted(() => ({
  button: vi.fn((_props: ButtonProps) => null),
  modal: vi.fn((_props: ModalProps) => null),
  success: vi.fn(),
}));

vi.mock("react-i18next", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));
vi.mock("../../components/help/FeatureHelp", () => ({ FeatureHelp: () => null }));
vi.mock("antd", async (original) => ({
  ...(await original<typeof import("antd")>()),
  App: { useApp: () => ({ message: { success: controls.success } }) },
  Button: controls.button,
  Modal: controls.modal,
}));

beforeEach(() => vi.clearAllMocks());

function render(restoreState: RuntimePreferencesEditorState["restoreState"]) {
  const preferences: RuntimePreferencesEditorState = {
    draft: null,
    loading: false,
    editorKey: 0,
    errorKey: "",
    clearError: vi.fn(),
    updateDraft: vi.fn(),
    canRestore: restoreState !== "saving",
    requestRestore: vi.fn(),
    cancelRestore: vi.fn(),
    confirmRestore: vi.fn().mockResolvedValue(true),
    restoreState,
  };
  renderToStaticMarkup(createElement(RuntimePreferencesCard, { preferences }));
  const button = controls.button.mock.calls.find(
    ([props]) => props.children === "home.runtimePreferences.restore.button",
  )?.[0];
  const modal = controls.modal.mock.lastCall![0];
  return { button, modal, preferences };
}

it("requires explicit confirmation before restoring runtime settings", async () => {
  const closed = render("closed");
  expect(closed.button?.onClick).toBe(closed.preferences.requestRestore);
  expect(closed.modal.open).toBe(false);
  expect(closed.preferences.confirmRestore).not.toHaveBeenCalled();

  const { modal, preferences } = render("confirming");
  expect(modal.open).toBe(true);
  expect(modal.onCancel).toBe(preferences.cancelRestore);
  expect(preferences.confirmRestore).not.toHaveBeenCalled();
  await modal.onOk!({} as React.MouseEvent<HTMLButtonElement>);
  expect(preferences.confirmRestore).toHaveBeenCalledOnce();
  expect(controls.success).toHaveBeenCalledOnce();
});

it("locks the confirmation controls while a restore is in progress", () => {
  const { modal, button } = render("saving");
  expect(button?.disabled).toBe(true);
  expect(modal.confirmLoading).toBe(true);
  expect(modal.cancelButtonProps?.disabled).toBe(true);
  expect(modal.closable).toBe(false);
  expect(modal.keyboard).toBe(false);
});
