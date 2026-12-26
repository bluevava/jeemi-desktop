import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  type PropsWithChildren,
} from "react";
import { App } from "antd";
import { useTranslation } from "react-i18next";

interface GuardState {
  dirty: boolean;
  message: string;
}

interface NavigationGuardValue {
  canLeave: () => Promise<boolean>;
  isDirty: () => boolean;
  clear: () => void;
  set: (state: GuardState) => void;
}

const NavigationGuardContext = createContext<NavigationGuardValue | null>(null);

export function NavigationGuardProvider({ children }: PropsWithChildren) {
  const { modal } = App.useApp();
  const { t } = useTranslation();
  const guard = useRef<GuardState>({ dirty: false, message: "" });
  const pending = useRef<Promise<boolean> | null>(null);

  const set = useCallback((state: GuardState) => {
    guard.current = state;
  }, []);
  const clear = useCallback(() => {
    guard.current = { dirty: false, message: "" };
  }, []);
  const isDirty = useCallback(() => guard.current.dirty, []);
  const canLeave = useCallback(() => {
    if (!guard.current.dirty) {
      return Promise.resolve(true);
    }
    if (pending.current) {
      return pending.current;
    }
    const prompt = new Promise<boolean>((resolve) => {
      modal.confirm({
        centered: true,
        title: t("common.unsavedTitle"),
        content: guard.current.message,
        okText: t("common.discardChanges"),
        cancelText: t("common.keepEditing"),
        okButtonProps: { danger: true },
        onOk: () => resolve(true),
        onCancel: () => resolve(false),
      });
    }).finally(() => {
      pending.current = null;
    });
    pending.current = prompt;
    return prompt;
  }, [modal, t]);
  const value = useMemo(
    () => ({ canLeave, isDirty, clear, set }),
    [canLeave, isDirty, clear, set],
  );

  return (
    <NavigationGuardContext.Provider value={value}>
      {children}
    </NavigationGuardContext.Provider>
  );
}

export function useNavigationGuard() {
  const value = useContext(NavigationGuardContext);
  if (!value) {
    throw new Error("useNavigationGuard must be used inside NavigationGuardProvider");
  }
  return value;
}

export function useUnsavedChangesGuard(dirty: boolean, message: string) {
  const guard = useNavigationGuard();

  useEffect(() => {
    guard.set({ dirty, message });
    const beforeUnload = (event: BeforeUnloadEvent) => {
      if (!dirty) {
        return;
      }
      event.preventDefault();
      event.returnValue = "";
    };
    window.addEventListener("beforeunload", beforeUnload);
    return () => {
      window.removeEventListener("beforeunload", beforeUnload);
      guard.clear();
    };
  }, [dirty, guard, message]);

  return guard;
}
