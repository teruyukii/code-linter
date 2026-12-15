import { InputPanel } from "@/components/lint/input-panel";
import { OutputPanel } from "@/components/lint/output-panel";

function App() {
  return (
    <div className="flex min-h-svh flex-col lg:h-svh">
      <header className="border-b px-6 py-4">
        <h1 className="text-xl font-semibold">Multi Language Linter</h1>
        <p className="text-sm text-muted-foreground">
          Find logic errors in Go and TypeScript code.
        </p>
      </header>
      <main className="mx-auto grid w-full max-w-7xl flex-1 gap-6 p-6 lg:min-h-0 lg:grid-cols-2">
        <InputPanel />
        <OutputPanel />
      </main>
    </div>
  );
}

export default App;
