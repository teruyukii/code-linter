import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ScrollArea } from "@/components/ui/scroll-area";

function OutputPanel() {
  return (
    <Card className="flex min-h-0 flex-col">
      <CardHeader>
        <CardTitle>Review</CardTitle>
        <CardDescription>Logic errors found in your code.</CardDescription>
      </CardHeader>
      <CardContent className="flex min-h-0 flex-1 flex-col">
        <ScrollArea className="min-h-72 flex-1 lg:min-h-0">
          <p className="text-sm text-muted-foreground">
            Results will appear here.
          </p>
        </ScrollArea>
      </CardContent>
    </Card>
  );
}

export { OutputPanel };
