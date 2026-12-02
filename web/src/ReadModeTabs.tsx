export type ReadMode = "query" | "scan" | "partiql";

export function ReadModeTabs({
  mode,
  onModeChange,
}: {
  mode: ReadMode;
  onModeChange: (m: ReadMode) => void;
}) {
  return (
    <div className="tabs read-tabs">
      <button
        type="button"
        className={mode === "query" ? "active" : ""}
        onClick={() => onModeChange("query")}
      >
        Query
      </button>
      <button
        type="button"
        className={mode === "scan" ? "active" : ""}
        onClick={() => onModeChange("scan")}
      >
        Scan
      </button>
      <button
        type="button"
        className={mode === "partiql" ? "active" : ""}
        onClick={() => onModeChange("partiql")}
      >
        PartiQL
      </button>
    </div>
  );
}