package dynamodb

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

type fakeBatchWriter struct {
	calls       int
	unprocessed map[int][]types.WriteRequest
}

func (f *fakeBatchWriter) BatchWriteItem(
	_ context.Context,
	params *dynamodb.BatchWriteItemInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.BatchWriteItemOutput, error) {
	f.calls++
	var tableName string
	var chunk []types.WriteRequest
	for tn, reqs := range params.RequestItems {
		tableName = tn
		chunk = reqs
		break
	}
	out := &dynamodb.BatchWriteItemOutput{UnprocessedItems: map[string][]types.WriteRequest{}}
	if unproc, ok := f.unprocessed[f.calls]; ok && len(unproc) > 0 {
		out.UnprocessedItems[tableName] = unproc
		return out, nil
	}
	_ = chunk
	return out, nil
}

func TestChunkItemsOver25(t *testing.T) {
	items := make([]dtypes.ItemJSON, 30)
	for i := range items {
		items[i] = dtypes.ItemJSON{"id": {"S": []byte(`"x"`)}}
	}
	chunks := chunkItems(items, batchWriteSize)
	if len(chunks) != 2 {
		t.Fatalf("chunks %d want 2", len(chunks))
	}
	if len(chunks[0]) != 25 || len(chunks[1]) != 5 {
		t.Fatalf("chunk sizes %d %d", len(chunks[0]), len(chunks[1]))
	}
}

func TestBatchDeleteChunksOver25(t *testing.T) {
	fake := &fakeBatchWriter{}
	keys := make([]dtypes.ItemJSON, 30)
	for i := range keys {
		keys[i] = dtypes.ItemJSON{"id": {"S": []byte(`"x"`)}}
	}
	deleted, unproc, _, err := batchWriteDeleteItems(context.Background(), fake, "t", keys)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 30 {
		t.Fatalf("deleted %d want 30, calls %d", deleted, fake.calls)
	}
	if unproc != 0 {
		t.Fatalf("unprocessed %d", unproc)
	}
	if fake.calls != 2 {
		t.Fatalf("calls %d want 2", fake.calls)
	}
}

func TestBatchDeleteRetriesUnprocessed(t *testing.T) {
	fake := &fakeBatchWriter{
		unprocessed: map[int][]types.WriteRequest{
			1: {{DeleteRequest: &types.DeleteRequest{Key: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{Value: "a"},
			}}}},
		},
	}
	keys := []dtypes.ItemJSON{
		{"id": {"S": []byte(`"a"`)}},
		{"id": {"S": []byte(`"b"`)}},
	}
	deleted, unproc, _, err := batchWriteDeleteItems(context.Background(), fake, "t", keys)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 2 {
		t.Fatalf("deleted %d want 2", deleted)
	}
	if unproc != 0 {
		t.Fatalf("unprocessed %d", unproc)
	}
	if fake.calls < 2 {
		t.Fatalf("expected retry, calls=%d", fake.calls)
	}
}

func TestBatchWriteRetriesUnprocessed(t *testing.T) {
	fake := &fakeBatchWriter{
		unprocessed: map[int][]types.WriteRequest{
			1: {{PutRequest: &types.PutRequest{Item: map[string]types.AttributeValue{
				"id": &types.AttributeValueMemberS{Value: "a"},
			}}}},
		},
	}
	items := []dtypes.ItemJSON{
		{"id": {"S": []byte(`"a"`)}},
		{"id": {"S": []byte(`"b"`)}},
	}
	written, unproc, failed, err := batchWritePutItems(context.Background(), fake, "t", items)
	if err != nil {
		t.Fatal(err)
	}
	if failed != 0 {
		t.Fatalf("failed %d", failed)
	}
	if written != 2 {
		t.Fatalf("written %d want 2, calls %d", written, fake.calls)
	}
	if unproc != 0 {
		t.Fatalf("unprocessed %d", unproc)
	}
	if fake.calls < 2 {
		t.Fatalf("expected retry, calls=%d", fake.calls)
	}
}