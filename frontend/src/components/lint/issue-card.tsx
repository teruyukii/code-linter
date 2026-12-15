import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import type { LintIssue } from "@/types/lint";

function IssueCard({ issue }: { issue: LintIssue }) {
  return (
    <Card size="sm">
      <CardContent className="flex flex-col gap-3">
        <Badge variant="secondary" className="w-fit">
          {issue.lines}
        </Badge>
        <p className="text-sm">{issue.explanation}</p>
        <pre className="overflow-x-auto rounded-md bg-muted p-3 font-mono text-sm">
          {issue.fix}
        </pre>
      </CardContent>
    </Card>
  );
}

export { IssueCard };
