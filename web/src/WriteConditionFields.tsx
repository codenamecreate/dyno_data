import { useState } from "react";
import type { CustomConditionInput } from "./types";

interface Props {
  guardEnabled: boolean;
  onGuardEnabled: (v: boolean) => void;
  custom?: CustomConditionInput;
  onCustomChange: (custom: CustomConditionInput | undefined) => void;
}

export function WriteConditionFields({
  guardEnabled,
  onGuardEnabled,
  custom,
  onCustomChange,
}: Props) {
  const [open, setOpen] = useState(false);
  return (
    <div className="write-condition-fields">
      <label className="toggle-label">
        <input
          type="checkbox"
          checked={guardEnabled}
          onChange={(e) => onGuardEnabled(e.target.checked)}
        />
        Guard against concurrent edits
      </label>
      <details
        open={open}
        onToggle={(e) => setOpen((e.target as HTMLDetailsElement).open)}
        className="custom-condition-details"
      >
        <summary>Custom ConditionExpression (optional)</summary>
        <div className="field" style={{ marginTop: 8 }}>
          <label>ConditionExpression</label>
          <input
            value={custom?.conditionExpression ?? ""}
            onChange={(e) => {
              const expr = e.target.value;
              if (!expr.trim()) {
                onCustomChange(undefined);
                return;
              }
              onCustomChange({
                conditionExpression: expr,
                expressionAttributeNames: custom?.expressionAttributeNames,
                expressionAttributeValues: custom?.expressionAttributeValues,
              });
            }}
            placeholder="attribute_exists(#status)"
            spellCheck={false}
          />
        </div>
        <div className="field">
          <label>ExpressionAttributeNames (JSON)</label>
          <textarea
            rows={2}
            value={
              custom?.expressionAttributeNames
                ? JSON.stringify(custom.expressionAttributeNames, null, 2)
                : ""
            }
            onChange={(e) => {
              const text = e.target.value.trim();
              let names: Record<string, string> | undefined;
              if (text) {
                try {
                  names = JSON.parse(text) as Record<string, string>;
                } catch {
                  return;
                }
              }
              if (!custom?.conditionExpression?.trim()) return;
              onCustomChange({
                conditionExpression: custom.conditionExpression,
                expressionAttributeNames: names,
                expressionAttributeValues: custom.expressionAttributeValues,
              });
            }}
            placeholder='{"#status": "status"}'
            spellCheck={false}
          />
        </div>
        <div className="field">
          <label>ExpressionAttributeValues (DynamoDB JSON map)</label>
          <textarea
            rows={3}
            value={
              custom?.expressionAttributeValues
                ? JSON.stringify(custom.expressionAttributeValues, null, 2)
                : ""
            }
            onChange={(e) => {
              const text = e.target.value.trim();
              let values: Record<string, unknown> | undefined;
              if (text) {
                try {
                  values = JSON.parse(text) as Record<string, unknown>;
                } catch {
                  return;
                }
              }
              if (!custom?.conditionExpression?.trim()) return;
              onCustomChange({
                conditionExpression: custom.conditionExpression,
                expressionAttributeNames: custom.expressionAttributeNames,
                expressionAttributeValues: values as CustomConditionInput["expressionAttributeValues"],
              });
            }}
            placeholder='{":v": {"S": "open"}}'
            spellCheck={false}
          />
        </div>
      </details>
    </div>
  );
}