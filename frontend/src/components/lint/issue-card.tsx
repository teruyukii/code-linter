import { CodeEditor } from "@/components/code-editor";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import type { Language, LintIssue } from "@/types/lint";

type IssueCardProps = {
  issue: LintIssue;
  language: Language;
};

function firstLine(lines: string): number {
  const match = /\d+/.exec(lines);
  return match ? Number(match[0]) : 1;
}

function IssueCard({ issue, language }: IssueCardProps) {
  return (
    <Card size="sm">
      <CardContent className="flex flex-col gap-3">
        <Badge variant="secondary" className="w-fit">
          {issue.lines}
        </Badge>
        <p className="text-sm">{issue.explanation}</p>
        <CodeEditor
          value={issue.fix}
          language={language}
          firstLineNumber={firstLine(issue.lines)}
          readOnly
        />
      </CardContent>
    </Card>
  );
}

export { IssueCard };
