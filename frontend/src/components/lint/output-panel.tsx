import { IssueCard } from "@/components/lint/issue-card";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useLintStore } from "@/stores/lint-store";

function OutputPanel() {
  const cached = useLintStore(
    (s) => s.status === "success" && s.result?.metadata.cached === true,
  );

  return (
    <Card className="flex min-h-0 flex-col">
      <CardHeader>
        <CardTitle>Review</CardTitle>
        <CardDescription>Logic errors found in your code.</CardDescription>
        {cached && (
          <CardAction>
            <Badge variant="outline">Cached</Badge>
          </CardAction>
        )}
      </CardHeader>
      <CardContent className="flex min-h-0 flex-1 flex-col">
        <div className="min-h-72 flex-1 overflow-y-auto p-px lg:min-h-0">
          <OutputContent />
        </div>
      </CardContent>
    </Card>
  );
}

function errorTitle(status: number | null): string {
  switch (status) {
    case 0:
      return "Connection error";
    case 400:
      return "Invalid input";
    case 413:
      return "Code too large";
    case 503:
      return "Linter is busy";
    case 504:
      return "Review timed out";
    default:
      return "Couldn't review code";
  }
}

function OutputContent() {
  const status = useLintStore((s) => s.status);
  const result = useLintStore((s) => s.result);
  const error = useLintStore((s) => s.error);

  if (status === "loading") {
    return (
      <div className="flex flex-col gap-4">
        <Skeleton className="h-32 w-full" />
        <Skeleton className="h-32 w-full" />
      </div>
    );
  }

  if (status === "error" && error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>{errorTitle(error.status)}</AlertTitle>
        <AlertDescription>{error.message}</AlertDescription>
      </Alert>
    );
  }

  if (status === "success" && result) {
    if (result.issues.length === 0) {
      return (
        <p className="text-sm text-muted-foreground">No logic errors found.</p>
      );
    }
    return (
      <div className="flex flex-col gap-4">
        {result.issues.map((issue, i) => (
          <IssueCard key={i} issue={issue} language={result.language} />
        ))}
      </div>
    );
  }

  return (
    <p className="text-sm text-muted-foreground">Results will appear here.</p>
  );
}

export { OutputPanel };
