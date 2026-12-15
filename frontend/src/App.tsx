import { useState } from "react";
import { toast } from "sonner";
import { CodeEditor } from "@/components/code-editor";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ScrollArea } from "@/components/ui/scroll-area";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

function App() {
  const [language, setLanguage] = useState<"go" | "typescript">("go");
  const [code, setCode] = useState("");

  return (
    <main className="mx-auto flex min-h-svh max-w-3xl flex-col gap-6 p-8">
      <h1 className="text-3xl font-bold">Multi Language Linter</h1>

      <div className="flex gap-2">
        <Select
          value={language}
          onValueChange={(v) => setLanguage(v as "go" | "typescript")}
        >
          <SelectTrigger className="w-40">
            <SelectValue placeholder="Language" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="go">Go</SelectItem>
            <SelectItem value="typescript">TypeScript</SelectItem>
          </SelectContent>
        </Select>
        <Tooltip>
          <TooltipTrigger asChild>
            <Button onClick={() => toast.success("Toast works")}>Lint</Button>
          </TooltipTrigger>
          <TooltipContent>Shows a toast</TooltipContent>
        </Tooltip>
      </div>

      <CodeEditor
        value={code}
        onChange={setCode}
        language={language}
        placeholder="Paste code here"
        className="h-72"
      />

      <Separator />

      <ScrollArea className="h-64 rounded-lg border p-4">
        <div className="flex flex-col gap-4">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Badge variant="secondary">L3-L5</Badge>
                Loop variable captured
              </CardTitle>
              <CardDescription>Sample explanation text.</CardDescription>
            </CardHeader>
            <CardContent>
              <pre className="rounded-md bg-muted p-3 font-mono text-sm">
                fix code here
              </pre>
            </CardContent>
          </Card>
          <Skeleton className="h-24 w-full" />
        </div>
      </ScrollArea>

      <Alert variant="destructive">
        <AlertTitle>Request failed</AlertTitle>
        <AlertDescription>Sample 502 error message.</AlertDescription>
      </Alert>
    </main>
  );
}

export default App;
