import { go } from "@codemirror/lang-go";
import { javascript } from "@codemirror/lang-javascript";
import { tags as t } from "@lezer/highlight";
import { createTheme } from "@uiw/codemirror-themes";
import CodeMirror, {
  EditorView,
  type Extension,
  lineNumbers,
} from "@uiw/react-codemirror";
import { useMemo } from "react";
import { cn } from "@/lib/utils";
import type { Language } from "@/types/lint";

const languageExtensions: Record<Language, () => Extension> = {
  go: () => go(),
  typescript: () => javascript({ typescript: true }),
};

// Uses the shadcn CSS variables so the editor follows the stone theme.
const stoneTheme = createTheme({
  theme: "dark",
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
  styles: [
    {
      tag: [t.comment, t.lineComment, t.blockComment],
      color: "var(--muted-foreground)",
      fontStyle: "italic",
    },
    {
      tag: [t.keyword, t.controlKeyword, t.moduleKeyword, t.operatorKeyword],
      color: "oklch(0.76 0.12 300)",
    },
    {
      tag: [t.string, t.special(t.string), t.regexp],
      color: "oklch(0.8 0.12 150)",
    },
    { tag: [t.number, t.bool, t.null, t.atom], color: "oklch(0.8 0.13 60)" },
    {
      tag: [t.typeName, t.className, t.namespace],
      color: "oklch(0.82 0.1 200)",
    },
    {
      tag: [t.function(t.variableName), t.function(t.propertyName)],
      color: "oklch(0.78 0.11 250)",
    },
    {
      tag: [t.definition(t.variableName), t.propertyName],
      color: "var(--foreground)",
    },
    { tag: [t.operator, t.punctuation], color: "var(--muted-foreground)" },
  ],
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
      ...(readOnly ? [EditorView.lineWrapping] : []),
    ],
    [language, readOnly, firstLineNumber],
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
        theme={stoneTheme}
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
