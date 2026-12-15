import { IssueCard } from "@/components/lint/issue-card";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Skeleton } from "@/components/ui/skeleton";
import { useLintStore } from "@/stores/lint-store";

function OutputPanel() {
  return (
    <Card className="flex min-h-0 flex-col">
      <CardHeader>
        <CardTitle>Review</CardTitle>
        <CardDescription>Logic errors found in your code.</CardDescription>
      </CardHeader>
      <CardContent className="flex min-h-0 flex-1 flex-col">
        <ScrollArea className="min-h-72 flex-1 lg:min-h-0">
          <OutputContent />
        </ScrollArea>
      </CardContent>
    </Card>
  );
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

  if (status === "error") {
    return (
      <Alert variant="destructive">
        <AlertTitle>Request failed</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    );
  }

  if (status === "success" && result) {
    if (result.issues.length === 0) {
      return (
        <p className="text-sm text-muted-foreground">
          No logic errors found.
        </p>
      );
    }
    return (
      <div className="flex flex-col gap-4">
        {result.issues.map((issue, i) => (
          <IssueCard key={i} issue={issue} />
        ))}
      </div>
    );
  }

  return (
    <p className="text-sm text-muted-foreground">Results will appear here.</p>
  );
}

export { OutputPanel };
