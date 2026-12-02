package dynamodb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

const DefaultMaxExportItems = 10000

// ExportInput configures streamed table export.
type ExportInput struct {
	Format    string       `json:"format"` // csv, dynamodb_json, plain_json
	IndexName string       `json:"indexName,omitempty"`
	Filters   []FilterRule `json:"filters,omitempty"`
	Columns   []string     `json:"columns,omitempty"`
	MaxItems  int          `json:"maxItems,omitempty"`
}

// ExportStats is returned in a trailing response header for streamed exports.
type ExportStats struct {
	ItemsExported int   `json:"itemsExported"`
	Truncated     bool  `json:"truncated"`
	DurationMs    int64 `json:"durationMs"`
}

type scanExportAPI interface {
	Scan(ctx context.Context, params *dynamodb.ScanInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
}

// StreamTableExport scans and writes export output to w, respecting ctx cancellation and maxItems.
func StreamTableExport(
	ctx context.Context,
	api scanExportAPI,
	tableName string,
	in ExportInput,
	w io.Writer,
) (*ExportStats, error) {
	start := time.Now()
	maxItems := in.MaxItems
	if maxItems <= 0 {
		maxItems = DefaultMaxExportItems
	}

	filterExpr, err := CompileFilterRules(in.Filters)
	if err != nil {
		return nil, err
	}

	format := in.Format
	if format == "" {
		format = "csv"
	}

	var columns []string
	if len(in.Columns) > 0 {
		columns = append([]string(nil), in.Columns...)
	}

	exported := 0
	truncated := false
	var lek map[string]types.AttributeValue

	switch format {
	case "csv":
		headerWritten := false
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			page, nextKey, err := scanExportPage(ctx, api, tableName, in, filterExpr, lek, maxItems-exported)
			if err != nil {
				return nil, err
			}
			if len(page) == 0 && nextKey == nil {
				break
			}
			if !headerWritten {
				if len(columns) == 0 {
					columns = DiscoverExportColumns(page, nil)
				}
				if _, err := w.Write([]byte(csvEscapeRow(columns))); err != nil {
					return nil, err
				}
				headerWritten = true
			}
			for _, item := range page {
				if exported >= maxItems {
					truncated = true
					break
				}
				row := make([]string, len(columns))
				for i, col := range columns {
					row[i] = AttrToCSVCell(item[col])
				}
				if _, err := w.Write([]byte(csvEscapeRow(row))); err != nil {
					return nil, err
				}
				exported++
			}
			if exported >= maxItems {
				if nextKey != nil {
					truncated = true
				}
				break
			}
			lek = nextKey
			if lek == nil {
				break
			}
		}
	case "dynamodb_json", "plain_json":
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			page, nextKey, err := scanExportPage(ctx, api, tableName, in, filterExpr, lek, maxItems-exported)
			if err != nil {
				return nil, err
			}
			for _, item := range page {
				if exported >= maxItems {
					truncated = true
					break
				}
				var line []byte
				if format == "plain_json" {
					plain, convErr := ItemToPlainMap(item)
					if convErr != nil {
						return nil, convErr
					}
					line, err = json.Marshal(plain)
				} else {
					line, err = json.Marshal(item)
				}
				if err != nil {
					return nil, err
				}
				line = append(line, '\n')
				if _, err := w.Write(line); err != nil {
					return nil, err
				}
				exported++
			}
			if exported >= maxItems {
				if nextKey != nil {
					truncated = true
				}
				break
			}
			if len(page) == 0 && nextKey == nil {
				break
			}
			lek = nextKey
			if lek == nil {
				break
			}
		}
	default:
		return nil, fmt.Errorf("unknown export format %q", format)
	}

	return &ExportStats{
		ItemsExported: exported,
		Truncated:     truncated,
		DurationMs:    time.Since(start).Milliseconds(),
	}, nil
}

func scanExportPage(
	ctx context.Context,
	api scanExportAPI,
	tableName string,
	in ExportInput,
	filterExpr *ExpressionBundle,
	lek map[string]types.AttributeValue,
	limit int,
) ([]dtypes.ItemJSON, map[string]types.AttributeValue, error) {
	if limit <= 0 {
		return nil, nil, nil
	}
	pageLimit := int32(limit)
	if pageLimit > MaxReadLimit {
		pageLimit = MaxReadLimit
	}
	req := &dynamodb.ScanInput{
		TableName:              aws.String(tableName),
		ExclusiveStartKey:        lek,
		Limit:                  aws.Int32(pageLimit),
		ReturnConsumedCapacity: types.ReturnConsumedCapacityNone,
	}
	if in.IndexName != "" {
		req.IndexName = aws.String(in.IndexName)
	}
	if filterExpr != nil {
		req.FilterExpression = &filterExpr.Expression
		req.ExpressionAttributeNames = filterExpr.ExpressionAttributeNames
		req.ExpressionAttributeValues = filterExpr.ExpressionAttributeValues
	}
	out, err := api.Scan(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	items, err := dtypes.ItemsFromSDK(out.Items)
	if err != nil {
		return nil, nil, err
	}
	return items, out.LastEvaluatedKey, nil
}

// StreamTableExportService is a convenience wrapper on Service.
func (s *Service) StreamTableExport(ctx context.Context, tableName string, in ExportInput, w io.Writer) (*ExportStats, error) {
	return StreamTableExport(ctx, s.DDB, tableName, in, w)
}