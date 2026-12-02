package dynamodb

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

type fakePartiQL struct {
	last *dynamodb.ExecuteStatementInput
	out  *dynamodb.ExecuteStatementOutput
	err  error
}

func (f *fakePartiQL) ExecuteStatement(
	_ context.Context,
	params *dynamodb.ExecuteStatementInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.ExecuteStatementOutput, error) {
	f.last = params
	if f.err != nil {
		return nil, f.err
	}
	if f.out != nil {
		return f.out, nil
	}
	return &dynamodb.ExecuteStatementOutput{
		Items: []map[string]types.AttributeValue{
			{"id": &types.AttributeValueMemberS{Value: "1"}},
		},
	}, nil
}

func TestExecutePartiQLSelect(t *testing.T) {
	fake := &fakePartiQL{}
	res, err := ExecutePartiQL(context.Background(), fake, PartiQLInput{
		Statement: `SELECT * FROM "t"`,
		Limit:     10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsWrite {
		t.Fatal("select should not be write")
	}
	if len(res.Items) != 1 {
		t.Fatalf("items %d", len(res.Items))
	}
	if fake.last == nil || aws.ToInt32(fake.last.Limit) != 10 {
		t.Fatal("limit not passed")
	}
}

func TestExecutePartiQLParameters(t *testing.T) {
	fake := &fakePartiQL{}
	_, err := ExecutePartiQL(context.Background(), fake, PartiQLInput{
		Statement: `SELECT * FROM "t" WHERE id = ?`,
		Parameters: []dtypes.AttrJSON{
			{"S": json.RawMessage(`"x"`)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(fake.last.Parameters) != 1 {
		t.Fatalf("params %d", len(fake.last.Parameters))
	}
}