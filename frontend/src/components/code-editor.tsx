import { go } from "@codemirror/lang-go";
import { javascript } from "@codemirror/lang-javascript";
import { vscodeDarkInit } from "@uiw/codemirror-theme-vscode";
import CodeMirror, { type Extension, lineNumbers } from "@uiw/react-codemirror";
import { useMemo } from "react";
import { cn } from "@/lib/utils";
import type { Language } from "@/types/lint";

const languageExtensions: Record<Language, () => Extension> = {
  go: () => go(),
  typescript: () => javascript({ typescript: true }),
};

const editorTheme = vscodeDarkInit({
  settings: {
    background: "transparent",
    foreground: "var(--foreground)",
    caret: "var(--foreground)",
    selection: "color-mix(in oklch, var(--foreground) 20%, transparent)",
    selectionMatch: "color-mix(in oklch, var(--foreground) 10%, transparent)",
    lineHighlight: "color-mix(in oklch, var(--muted) 50%, transparent)",
    gutterBackground: "transparent",
    gutterForeground: "var(--muted-foreground)",
    gutterActiveForeground: "var(--foreground)",
    gutterBorder: "transparent",
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
  },
});

type CodeEditorProps = {
  value: string;
  onChange?: (value: string) => void;
  language: Language;
  placeholder?: string;
  className?: string;
  readOnly?: boolean;
  firstLineNumber?: number;
};

function CodeEditor({
  value,
  onChange,
  language,
  placeholder,
  className,
  readOnly = false,
  firstLineNumber = 1,
}: CodeEditorProps) {
  const extensions = useMemo(
    () => [
      languageExtensions[language](),
      lineNumbers({ formatNumber: (n) => String(n + firstLineNumber - 1) }),
    ],
    [language, firstLineNumber],
  );

  return (
    <div
      className={cn(
        "overflow-hidden rounded-lg border border-input bg-input/30 text-sm transition-[color,box-shadow]",
        "focus-within:border-ring focus-within:ring-3 focus-within:ring-ring/50",
        "[&_.cm-editor]:h-full [&_.cm-editor.cm-focused]:outline-none",
        className,
      )}
    >
      <CodeMirror
        value={value}
        onChange={onChange}
        extensions={extensions}
        theme={editorTheme}
        placeholder={placeholder}
        height="100%"
        className="h-full"
        editable={!readOnly}
        readOnly={readOnly}
        basicSetup={{
          foldGutter: false,
          lineNumbers: false,
          autocompletion: false,
          highlightActiveLine: !readOnly,
          highlightActiveLineGutter: !readOnly,
        }}
      />
    </div>
  );
}

export { CodeEditor };
