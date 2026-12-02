package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
	ddb "github.com/codenamecreate/dyno_data/internal/dynamodb"
)

func runDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "emit JSON report")
	profile := fs.String("profile", "", "optional profile for live connectivity check")
	region := fs.String("region", "", "region for connectivity check")
	endpoint := fs.String("endpoint", "", "optional DynamoDB endpoint for connectivity check")
	if err := fs.Parse(args); err != nil {
		return err
	}

	testConn := func(ctx context.Context, spec awsinternal.ConnectionSpec) (*awsinternal.DoctorConnectivity, error) {
		cfg, err := awsinternal.LoadAWSConfig(ctx, spec)
		if err != nil {
			return nil, err
		}
		svc := ddb.NewService(cfg, spec.EndpointURL)
		local := spec.IsLocalEndpoint()
		reg := spec.Region
		if reg == "" {
			reg = "us-east-1"
		}
		res, err := svc.TestConnection(ctx, local, reg)
		if err != nil {
			return &awsinternal.DoctorConnectivity{OK: false, Error: err.Error()}, nil
		}
		return &awsinternal.DoctorConnectivity{
			OK:        true,
			AccountID: res.AccountID,
			ARN:       res.ARN,
			Source:    res.Source,
		}, nil
	}

	report, err := awsinternal.RunDoctor(context.Background(), awsinternal.DoctorOptions{
		Profile:  *profile,
		Region:   *region,
		Endpoint: *endpoint,
	}, testConn)
	if err != nil {
		return err
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	fmt.Print(awsinternal.FormatDoctorHuman(report))
	return nil
}