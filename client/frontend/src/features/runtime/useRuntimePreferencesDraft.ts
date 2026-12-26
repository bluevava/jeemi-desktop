import { useEffect, useMemo, useRef, useState } from "react";

import { useRuntimeStatus } from "../../app/runtime/RuntimeStatusContext";
import type { RuntimePreferences } from "../../types/runtime";

const autoSaveDelayMilliseconds = 450;

type RestoreState = "closed" | "confirming" | "saving" | "failed";

export interface RuntimePreferencesEditorState {
  clearError: () => void;
  draft: RuntimePreferences | null;
  editorKey: number;
  errorKey: string;
  loading: boolean;
  canRestore: boolean;
  restoreState: RestoreState;
  requestRestore: () => void;
  cancelRestore: () => void;
  confirmRestore: () => Promise<boolean>;
  updateDraft: (update: Partial<RuntimePreferences>) => void;
}

export function useRuntimePreferencesDraft(): RuntimePreferencesEditorState {
  const {
    actionBusy,
    runtimePreferences,
    preferencesBusy,
    preferencesError,
    preferencesLoading,
    restorePreferences,
    savePreferences,
  } = useRuntimeStatus();
  const [persisted, setPersisted] = useState<RuntimePreferences | null>(null);
  const [draft, setDraft] = useState<RuntimePreferences | null>(null);
  const [errorKey, setErrorKey] = useState("");
  const [restoreState, setRestoreState] = useState<RestoreState>("closed");
  const [editorKey, setEditorKey] = useState(0);
  const activeEditor = useRef(0);
  const restoring = useRef(false);
  const canRestore =
    draft !== null && !preferencesLoading && !preferencesBusy && !actionBusy;
  const saveRevision = useRef(0);
  const previousSharedSnapshot = useRef("");
  const dirty = useMemo(
    () =>
      persisted !== null &&
      draft !== null &&
      JSON.stringify(persisted) !== JSON.stringify(draft),
    [draft, persisted],
  );

  useEffect(() => {
    if (!runtimePreferences) return;
    const previousSnapshot = previousSharedSnapshot.current;
    setDraft((current) =>
      current === null || JSON.stringify(current) === previousSnapshot
        ? runtimePreferences
        : { ...current, outboundMode: runtimePreferences.outboundMode },
    );
    setPersisted(runtimePreferences);
    previousSharedSnapshot.current = JSON.stringify(runtimePreferences);
  }, [runtimePreferences]);

  useEffect(() => {
    if (preferencesError && !runtimePreferences) {
      setErrorKey("home.runtimePreferences.errors.load");
    }
  }, [preferencesError, runtimePreferences]);

  useEffect(() => {
    if (!draft || !persisted || !dirty || restoreState !== "closed") return;
    const revision = ++saveRevision.current;
    const timer = window.setTimeout(() => {
      if (revision !== saveRevision.current) return;
      setErrorKey("");
      void savePreferences(draft)
        .then((saved) => {
          if (saveRevision.current !== revision) return;
          setPersisted(saved);
          setDraft(saved);
        })
        .catch(() => {
          if (saveRevision.current === revision) {
            setErrorKey("home.runtimePreferences.errors.save");
          }
        });
    }, autoSaveDelayMilliseconds);
    return () => window.clearTimeout(timer);
  }, [dirty, draft, persisted, restoreState, savePreferences]);

  const requestRestore = () => {
    if (!canRestore || restoreState !== "closed") return;
    // Cancel the pending debounce immediately. Canceling the dialog will
    // resume normal autosave for the unchanged draft.
    saveRevision.current++;
    setRestoreState("confirming");
  };

  const confirmRestore = async () => {
    if (!canRestore || restoring.current ||
      (restoreState !== "confirming" && restoreState !== "failed")) {
      return false;
    }
    restoring.current = true;
    setRestoreState("saving");
    try {
      const saved = await restorePreferences();
      // Remount local YAML and number editors even if their saved values
      // already matched the defaults. Ignore late commits from old editors.
      setEditorKey(++activeEditor.current);
      setPersisted(saved);
      setDraft(saved);
      setErrorKey("");
      setRestoreState("closed");
      return true;
    } catch {
      setRestoreState("failed");
      return false;
    } finally {
      restoring.current = false;
    }
  };

  return {
    clearError: () => setErrorKey(""),
    draft,
    editorKey,
    errorKey,
    loading: preferencesLoading,
    canRestore,
    restoreState,
    requestRestore,
    cancelRestore: () => {
      if (!restoring.current) setRestoreState("closed");
    },
    confirmRestore,
    updateDraft: (update) => {
      if (editorKey !== activeEditor.current) return;
      setDraft((current) => (current ? { ...current, ...update } : current));
      setErrorKey("");
    },
  };
}
