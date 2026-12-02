import type { WorkspaceTab } from "./workspaceStorage";

interface Props {
  tabs: WorkspaceTab[];
  activeId: string | null;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
}

export function WorkspaceTabBar({ tabs, activeId, onSelect, onClose }: Props) {
  if (tabs.length === 0) return null;
  return (
    <div className="workspace-tabs" role="tablist" aria-label="Open tables">
      {tabs.map((tab) => (
        <div key={tab.id} className="workspace-tab-wrap" role="presentation">
          <button
            type="button"
            role="tab"
            aria-selected={tab.id === activeId}
            className={`workspace-tab ${tab.id === activeId ? "active" : ""}`}
            onClick={() => onSelect(tab.id)}
          >
            {tab.tableName}
          </button>
          <button
            type="button"
            className="workspace-tab-close"
            aria-label={`Close ${tab.tableName}`}
            onClick={(e) => {
              e.stopPropagation();
              onClose(tab.id);
            }}
          >
            ×
          </button>
        </div>
      ))}
    </div>
  );
}