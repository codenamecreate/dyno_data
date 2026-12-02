package dynamodb

import (
	"regexp"
	"strings"
)

var (
	reLeadingSelect = regexp.MustCompile(`(?i)^select\b`)
	reLeadingWrite  = regexp.MustCompile(`(?i)^(insert|update|delete|replace)\b`)
)

// PartiQLStatementKind classifies a PartiQL statement after stripping comments/whitespace.
type PartiQLStatementKind int

const (
	PartiQLUnknown PartiQLStatementKind = iota
	PartiQLRead
	PartiQLWrite
)

// ClassifyPartiQLStatement returns whether the statement is a read (SELECT) or write.
func ClassifyPartiQLStatement(statement string) PartiQLStatementKind {
	s := stripPartiQLPreamble(statement)
	if reLeadingSelect.MatchString(s) {
		return PartiQLRead
	}
	if reLeadingWrite.MatchString(s) {
		return PartiQLWrite
	}
	return PartiQLUnknown
}

// PartiQLIsReadOnly reports true when the statement is a SELECT (read-only PartiQL).
func PartiQLIsReadOnly(statement string) bool {
	return ClassifyPartiQLStatement(statement) == PartiQLRead
}

// PartiQLIsWrite reports true for INSERT/UPDATE/DELETE/REPLACE statements.
func PartiQLIsWrite(statement string) bool {
	return ClassifyPartiQLStatement(statement) == PartiQLWrite
}

func stripPartiQLPreamble(statement string) string {
	s := strings.TrimSpace(statement)
	for s != "" {
		if strings.HasPrefix(s, "--") {
			if nl := strings.IndexByte(s, '\n'); nl >= 0 {
				s = strings.TrimSpace(s[nl+1:])
				continue
			}
			return ""
		}
		if strings.HasPrefix(s, "/*") {
			if end := strings.Index(s, "*/"); end >= 0 {
				s = strings.TrimSpace(s[end+2:])
				continue
			}
			return ""
		}
		break
	}
	return s
}