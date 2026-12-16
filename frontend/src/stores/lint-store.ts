import { create } from "zustand";
import { ApiError, lint as postLint } from "@/lib/api";
import type { Language, LintResponse } from "@/types/lint";

type LintStatus = "idle" | "loading" | "success" | "error";

type LintError = {
  status: number | null;
  message: string;
};

type LintState = {
  language: Language;
  code: string;
  status: LintStatus;
  result: LintResponse | null;
  error: LintError | null;
  setLanguage: (language: Language) => void;
  setCode: (code: string) => void;
  lint: () => Promise<void>;
};

let controller: AbortController | null = null;

function abortInFlight() {
  controller?.abort();
  controller = null;
}

export const useLintStore = create<LintState>()((set, get) => ({
  language: "go",
  code: "",
  status: "idle",
  result: null,
  error: null,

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
        error:
          err instanceof ApiError
            ? { status: err.status, message: err.message }
            : {
                status: null,
                message: "Something unexpected happened. Please try again.",
              },
      });
    } finally {
      if (controller === current) controller = null;
    }
  },
}));
