import { CodeEditor } from "@/components/code-editor";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { LANGUAGE_LABELS } from "@/lib/lint-labels";
import { useLintStore } from "@/stores/lint-store";
import { LANGUAGES, type Language } from "@/types/lint";

function InputPanel() {
  const language = useLintStore((s) => s.language);
  const code = useLintStore((s) => s.code);
  const setLanguage = useLintStore((s) => s.setLanguage);
  const setCode = useLintStore((s) => s.setCode);

  return (
    <Card className="flex min-h-0 flex-col">
      <CardHeader>
        <CardTitle>Input</CardTitle>
        <CardDescription>Pick a language and paste your code.</CardDescription>
      </CardHeader>
      <CardContent className="flex min-h-0 flex-1 flex-col gap-3">
        <Select
          value={language}
          onValueChange={(v) => setLanguage(v as Language)}
        >
          <SelectTrigger className="w-40">
            <SelectValue placeholder="Language" />
          </SelectTrigger>
          <SelectContent>
            {LANGUAGES.map((lang) => (
              <SelectItem key={lang} value={lang}>
                {LANGUAGE_LABELS[lang]}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <CodeEditor
          value={code}
          onChange={setCode}
          language={language}
          placeholder="Paste code here"
          className="min-h-72 flex-1"
        />
      </CardContent>
    </Card>
  );
}

export { InputPanel };
