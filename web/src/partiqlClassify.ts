/** Mirrors server-side PartiQL read/write classification (comments + leading whitespace). */

export function stripPartiQLPreamble(statement: string): string {
  let s = statement.trimStart();
  for (;;) {
    if (s.startsWith("--")) {
      const nl = s.indexOf("\n");
      if (nl >= 0) {
        s = s.slice(nl + 1).trimStart();
        continue;
      }
      return "";
    }
    if (s.startsWith("/*")) {
      const end = s.indexOf("*/");
      if (end >= 0) {
        s = s.slice(end + 2).trimStart();
        continue;
      }
      return "";
    }
    break;
  }
  return s;
}

export function isPartiQLReadOnly(statement: string): boolean {
  const s = stripPartiQLPreamble(statement);
  return /^select\b/i.test(s);
}

export function isPartiQLWrite(statement: string): boolean {
  const s = stripPartiQLPreamble(statement);
  return /^(insert|update|delete|replace)\b/i.test(s);
}