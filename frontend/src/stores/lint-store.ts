import { create } from "zustand";
import { ApiError, lint as postLint } from "@/lib/api";
import type { Language, LintResponse } from "@/types/lint";

export type LintStatus = "idle" | "loading" | "success" | "error";

type LintState = {
  language: Language;
  code: string;
  status: LintStatus;
  result: LintResponse | null;
  error: string | null;
  setLanguage: (language: Language) => void;
  setCode: (code: string) => void;
  lint: () => Promise<void>;
  reset: () => void;
};

const initialState = {
  language: "go" as Language,
  code: "",
  status: "idle" as LintStatus,
  result: null,
  error: null,
};

let controller: AbortController | null = null;

function abortInFlight() {
  controller?.abort();
  controller = null;
}

export const useLintStore = create<LintState>()((set, get) => ({
  ...initialState,

  setLanguage: (language) => {
    abortInFlight();
    set({ language, status: "idle", result: null, error: null });
  },

  setCode: (code) => {
    abortInFlight();
    set({ code, status: "idle", result: null, error: null });
  },

  lint: async () => {
    const { language, code } = get();
    abortInFlight();
    const current = new AbortController();
    controller = current;

    set({ status: "loading", result: null, error: null });
    try {
      const result = await postLint({ language, code }, current.signal);
      set({ status: "success", result });
    } catch (err) {
      if (current.signal.aborted) return;
      set({
        status: "error",
        error: err instanceof ApiError ? err.message : "Unexpected error",
      });
    } finally {
      if (controller === current) controller = null;
    }
  },

  reset: () => {
    abortInFlight();
    set(initialState);
  },
}));
